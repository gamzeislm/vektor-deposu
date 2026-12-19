package dugum

// ★★★ BU DOSYA SİZİN YAZACAĞINIZ KISIMDIR (Görev A: sistem çağrılarıyla diske yazma) ★★★
//
// DiskDepo, Depo arayüzünü (depo.go) diske yazarak gerçekleştirmektedir. Düğüm
// "-depo disk" parametresiyle (docker-compose.yml'de DEPO=disk) bu depoyu kullanmaktadır.
// Bütün ayrıntılar ödev dokümanının "Görev A" bölümündedir. Özet:
//
// DOSYALAR (veri klasöründe, ikisi de yalnızca sona ekleme ile yazılmaktadır):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)
//
//	Bütün sayılar little-endian'dır. crc32, metin baytlarının IEEE CRC32 değeridir.
//
// KAYDET (yazma sırası değiştirilmemelidir):
//
//  1. metin.dat sonuna ekleyiniz → fsync
//  2. vektor.dat sonuna ekleyiniz → fsync
//  3. Ancak bundan sonra nil döndürünüz.
//
//	Aynı id ikinci kez gelirse diske yazmadan nil döndürünüz.
//
// AÇILIŞ (kill -9 sonrası kurtarma):
//
//  1. metin.dat'ı baştan okuyunuz, her kaydın CRC'sini doğrulayınız ve bellekte
//     id → dosya ofseti haritasını kurunuz. Sondaki yarım ya da bozuk kaydı
//     ftruncate ile kesiniz.
//  2. vektor.dat boyutu 1544'ün katı değilse sondaki yarım kaydı kesiniz.
//     (metin.dat'ta olmayan id'lerin vektörleri ne olacak? Kurgulayınız.)
//  3. vektor.dat'ı mmap ile belleğe eşleyiniz.
//
// ARA:
//
//	mmap edilmiş vektor.dat üzerinde brute-force iç çarpım yapınız (vektor.IcCarpim,
//	vektor.EnIyiK hazırdır). Dosya büyüdükçe eşlemenin nasıl genişletileceğini
//	kurgulayınız ve README'de açıklayınız. Ara sürerken Kaydet gelebilmektedir.
//
// Kullanılabilecek paketler: os, syscall, golang.org/x/sys/unix, encoding/binary,
// hash/crc32, sync. Hazır veritabanı kütüphanesi kullanılamaz.

import (
	"encoding/binary"
	"hash/crc32"
	"os"
	"sync"

	"golang.org/x/sys/unix"
	"vektordeposu/vektor"
)

type DiskDepo struct {
	klasor      string
	metinDosya  *os.File
	vektorDosya *os.File
	ofsetler    map[uint64]int64
	mmapAlan    []byte
	kilit       sync.RWMutex
}

// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.

func AcDiskDepo(klasor string) (*DiskDepo, error) {
	err := os.MkdirAll(klasor, 0755)
	if err != nil {
		return nil, err
	}

	metinDosya, err := os.OpenFile(
		klasor+"/metin.dat",
		os.O_CREATE|os.O_RDWR,
		0644,
	)
	if err != nil {
		return nil, err
	}

	vektorDosya, err := os.OpenFile(
		klasor+"/vektor.dat",
		os.O_CREATE|os.O_RDWR,
		0644,
	)
	if err != nil {
		metinDosya.Close()
		return nil, err
	}

	d := &DiskDepo{
		klasor:      klasor,
		metinDosya:  metinDosya,
		vektorDosya: vektorDosya,
		ofsetler:    make(map[uint64]int64),
	}

	// 1. metin.dat dosyasını kurtar.
	bilgi, err := metinDosya.Stat()
	if err != nil {
		metinDosya.Close()
		vektorDosya.Close()
		return nil, err
	}

	dosyaBoyutu := bilgi.Size()
	ofset := int64(0)

	for ofset < dosyaBoyutu {
		if dosyaBoyutu-ofset < 16 {
			break
		}

		baslik := make([]byte, 16)
		n, err := metinDosya.ReadAt(baslik, ofset)
		if err != nil || n != 16 {
			break
		}

		id := binary.LittleEndian.Uint64(baslik[0:8])
		uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
		crc := binary.LittleEndian.Uint32(baslik[12:16])

		if int64(uzunluk) > dosyaBoyutu-ofset-16 {
			break
		}

		metinBaytlari := make([]byte, int(uzunluk))
		n, err = metinDosya.ReadAt(metinBaytlari, ofset+16)
		if err != nil || n != len(metinBaytlari) {
			break
		}

		if crc32.ChecksumIEEE(metinBaytlari) != crc {
			break
		}

		d.ofsetler[id] = ofset
		ofset += 16 + int64(uzunluk)
	}

	if ofset < dosyaBoyutu {
		err = metinDosya.Truncate(ofset)
		if err != nil {
			metinDosya.Close()
			vektorDosya.Close()
			return nil, err
		}
	}

	// 2. vektor.dat dosyasındaki yarım kaydı kes.
	vektorBilgi, err := vektorDosya.Stat()
	if err != nil {
		metinDosya.Close()
		vektorDosya.Close()
		return nil, err
	}

	vektorBoyutu := vektorBilgi.Size()
	kayitBoyutu := int64(8 + vektor.Bayt)
	tamBoyut := vektorBoyutu - (vektorBoyutu % kayitBoyutu)

	if tamBoyut != vektorBoyutu {
		err = vektorDosya.Truncate(tamBoyut)
		if err != nil {
			metinDosya.Close()
			vektorDosya.Close()
			return nil, err
		}
	}

	// Metin kaydı olmayan vektörleri ayıkla.
	vektorIDleri := make(map[uint64]bool)
	yeniOfset := int64(0)

	for eskiOfset := int64(0); eskiOfset < tamBoyut; eskiOfset += kayitBoyutu {
		kayit := make([]byte, kayitBoyutu)

		n, err := vektorDosya.ReadAt(kayit, eskiOfset)
		if err != nil || int64(n) != kayitBoyutu {
			metinDosya.Close()
			vektorDosya.Close()
			return nil, os.ErrInvalid
		}

		id := binary.LittleEndian.Uint64(kayit[0:8])

		if _, bulundu := d.ofsetler[id]; !bulundu {
			continue
		}

		if vektorIDleri[id] {
			continue
		}

		_, err = vektorDosya.WriteAt(kayit, yeniOfset)
		if err != nil {
			metinDosya.Close()
			vektorDosya.Close()
			return nil, err
		}

		vektorIDleri[id] = true
		yeniOfset += kayitBoyutu
	}

	err = vektorDosya.Truncate(yeniOfset)
	if err != nil {
		metinDosya.Close()
		vektorDosya.Close()
		return nil, err
	}

	err = vektorDosya.Sync()
	if err != nil {
		metinDosya.Close()
		vektorDosya.Close()
		return nil, err
	}

	// Vektörü bulunmayan metin kaydını ve sonrasını kaldır.
	kesmeOfseti := ofset

	for id, metinOfset := range d.ofsetler {
		if !vektorIDleri[id] && metinOfset < kesmeOfseti {
			kesmeOfseti = metinOfset
		}
	}

	if kesmeOfseti < ofset {
		err = metinDosya.Truncate(kesmeOfseti)
		if err != nil {
			metinDosya.Close()
			vektorDosya.Close()
			return nil, err
		}

		for id, metinOfset := range d.ofsetler {
			if metinOfset >= kesmeOfseti {
				delete(d.ofsetler, id)
			}
		}
	}

	// 3. vektor.dat dosyasını mmap ile belleğe eşle.
	vektorBilgi, err = vektorDosya.Stat()
	if err != nil {
		metinDosya.Close()
		vektorDosya.Close()
		return nil, err
	}

	if vektorBilgi.Size() > 0 {
		d.mmapAlan, err = unix.Mmap(
			int(vektorDosya.Fd()),
			0,
			int(vektorBilgi.Size()),
			unix.PROT_READ,
			unix.MAP_SHARED,
		)

		if err != nil {
			metinDosya.Close()
			vektorDosya.Close()
			return nil, err
		}
	}

	return d, nil
}
func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	d.kilit.Lock()
	defer d.kilit.Unlock()

	if _, varMi := d.ofsetler[id]; varMi {
		return nil
	}

	if len(v) != vektor.Bayt {
		return ErrYapilmadi
	}

	if uint64(len(metin)) > uint64(^uint32(0)) {
		return ErrYapilmadi
	}

	metinBaytlari := []byte(metin)

	metinKaydi := make([]byte, 16+len(metinBaytlari))

	binary.LittleEndian.PutUint64(metinKaydi[0:8], id)
	binary.LittleEndian.PutUint32(metinKaydi[8:12], uint32(len(metinBaytlari)))
	binary.LittleEndian.PutUint32(metinKaydi[12:16], crc32.ChecksumIEEE(metinBaytlari))

	copy(metinKaydi[16:], metinBaytlari)

	metinBilgi, err := d.metinDosya.Stat()
	if err != nil {
		return err
	}

	metinOfset := metinBilgi.Size()

	_, err = d.metinDosya.WriteAt(metinKaydi, metinOfset)
	if err != nil {
		return err
	}

	err = d.metinDosya.Sync()
	if err != nil {
		d.metinDosya.Truncate(metinOfset)
		return err
	}

	vektorBilgi, err := d.vektorDosya.Stat()
	if err != nil {
		d.metinDosya.Truncate(metinOfset)
		d.metinDosya.Sync()
		return err
	}

	vektorKaydi := make([]byte, 8+len(v))

	binary.LittleEndian.PutUint64(vektorKaydi[0:8], id)
	copy(vektorKaydi[8:], v)

	vektorOfset := vektorBilgi.Size()

	_, err = d.vektorDosya.WriteAt(vektorKaydi, vektorOfset)
	if err != nil {
		d.vektorDosya.Truncate(vektorOfset)
		d.metinDosya.Truncate(metinOfset)
		d.metinDosya.Sync()
		return err
	}

	err = d.vektorDosya.Sync()
	if err != nil {
		d.vektorDosya.Truncate(vektorOfset)
		d.vektorDosya.Sync()
		d.metinDosya.Truncate(metinOfset)
		d.metinDosya.Sync()
		return err
	}

	d.ofsetler[id] = metinOfset

	return nil
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	d.kilit.RLock()
	defer d.kilit.RUnlock()

	ofset, bulundu := d.ofsetler[id]
	if !bulundu {
		return "", false, nil
	}

	baslik := make([]byte, 16)

	_, err := d.metinDosya.ReadAt(baslik, ofset)
	if err != nil {
		return "", false, err
	}

	uzunluk := binary.LittleEndian.Uint32(baslik[8:12])

	metinBaytlari := make([]byte, uzunluk)

	_, err = d.metinDosya.ReadAt(metinBaytlari, ofset+16)
	if err != nil {
		return "", false, err
	}

	return string(metinBaytlari), true, nil
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	// TODO
	return nil, ErrYapilmadi
}

func (d *DiskDepo) Sayi() int {
	// TODO
	return 0
}

func (d *DiskDepo) Kapat() error {
	// TODO: munmap, close
	return nil
}
