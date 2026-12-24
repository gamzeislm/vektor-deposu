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
	"syscall"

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
	if err := os.MkdirAll(klasor, 0755); err != nil {
		return nil, err
	}

	metinDosya, err := os.OpenFile(klasor+"/metin.dat", os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}

	vektorDosya, err := os.OpenFile(klasor+"/vektor.dat", os.O_CREATE|os.O_RDWR, 0644)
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

	hataKapat := func(err error) (*DiskDepo, error) {
		if len(d.mmapAlan) > 0 {
			unix.Munmap(d.mmapAlan)
		}
		metinDosya.Close()
		vektorDosya.Close()
		return nil, err
	}

	bilgi, err := metinDosya.Stat()
	if err != nil {
		return hataKapat(err)
	}

	boyut := bilgi.Size()
	ofset := int64(0)

	for ofset+16 <= boyut {
		baslik := make([]byte, 16)
		if _, err := metinDosya.ReadAt(baslik, ofset); err != nil {
			break
		}

		id := binary.LittleEndian.Uint64(baslik[:8])
		uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
		crc := binary.LittleEndian.Uint32(baslik[12:16])

		if int64(uzunluk) > boyut-ofset-16 {
			break
		}

		metin := make([]byte, int(uzunluk))
		if _, err := metinDosya.ReadAt(metin, ofset+16); err != nil {
			break
		}

		if crc32.ChecksumIEEE(metin) != crc {
			break
		}

		d.ofsetler[id] = ofset
		ofset += 16 + int64(uzunluk)
	}

	if err := metinDosya.Truncate(ofset); err != nil {
		return hataKapat(err)
	}

	bilgi, err = vektorDosya.Stat()
	if err != nil {
		return hataKapat(err)
	}

	kayitBoyutu := int64(8 + vektor.Bayt)
	tamBoyut := bilgi.Size() - bilgi.Size()%kayitBoyutu

	if err := vektorDosya.Truncate(tamBoyut); err != nil {
		return hataKapat(err)
	}

	vektorIDleri := make(map[uint64]bool)

	for eskiOfset := int64(0); eskiOfset < tamBoyut; eskiOfset += kayitBoyutu {
		kayit := make([]byte, int(kayitBoyutu))
		if _, err := vektorDosya.ReadAt(kayit, eskiOfset); err != nil {
			return hataKapat(err)
		}

		id := binary.LittleEndian.Uint64(kayit[:8])
		if _, bulundu := d.ofsetler[id]; bulundu {
			vektorIDleri[id] = true
		}
	}

	kesmeOfseti := ofset
	for id, metinOfset := range d.ofsetler {
		if !vektorIDleri[id] && metinOfset < kesmeOfseti {
			kesmeOfseti = metinOfset
		}
	}

	if kesmeOfseti < ofset {
		if err := metinDosya.Truncate(kesmeOfseti); err != nil {
			return hataKapat(err)
		}

		for id, metinOfset := range d.ofsetler {
			if metinOfset >= kesmeOfseti {
				delete(d.ofsetler, id)
			}
		}
	}

	seen := make(map[uint64]bool)
	yeniOfset := int64(0)

	for eskiOfset := int64(0); eskiOfset < tamBoyut; eskiOfset += kayitBoyutu {
		kayit := make([]byte, int(kayitBoyutu))
		if _, err := vektorDosya.ReadAt(kayit, eskiOfset); err != nil {
			return hataKapat(err)
		}

		id := binary.LittleEndian.Uint64(kayit[:8])
		if _, bulundu := d.ofsetler[id]; !bulundu || seen[id] {
			continue
		}

		n, err := vektorDosya.WriteAt(kayit, yeniOfset)
		if err != nil {
			return hataKapat(err)
		}
		if n != len(kayit) {
			return hataKapat(os.ErrInvalid)
		}

		seen[id] = true
		yeniOfset += kayitBoyutu
	}

	if err := vektorDosya.Truncate(yeniOfset); err != nil {
		return hataKapat(err)
	}

	if err := metinDosya.Sync(); err != nil {
		return hataKapat(err)
	}
	if err := vektorDosya.Sync(); err != nil {
		return hataKapat(err)
	}

	bilgi, err = vektorDosya.Stat()
	if err != nil {
		return hataKapat(err)
	}

	if bilgi.Size() > 0 {
		d.mmapAlan, err = unix.Mmap(
			int(vektorDosya.Fd()),
			0,
			int(bilgi.Size()),
			unix.PROT_READ,
			unix.MAP_SHARED,
		)
		if err != nil {
			return hataKapat(err)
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
		return os.ErrInvalid
	}

	if uint64(len(metin)) > uint64(^uint32(0)) {
		return os.ErrInvalid
	}

	metinBilgi, err := d.metinDosya.Stat()
	if err != nil {
		return err
	}

	vektorBilgi, err := d.vektorDosya.Stat()
	if err != nil {
		return err
	}

	metinOfset := metinBilgi.Size()
	vektorOfset := vektorBilgi.Size()

	metinBayt := make([]byte, 16+len(metin))
	binary.LittleEndian.PutUint64(metinBayt[:8], id)
	binary.LittleEndian.PutUint32(metinBayt[8:12], uint32(len(metin)))
	binary.LittleEndian.PutUint32(metinBayt[12:16], crc32.ChecksumIEEE([]byte(metin)))
	copy(metinBayt[16:], metin)

	n, err := d.metinDosya.WriteAt(metinBayt, metinOfset)
	if err != nil || n != len(metinBayt) {
		d.metinDosya.Truncate(metinOfset)
		d.metinDosya.Sync()
		if err != nil {
			return err
		}
		return syscall.EIO
	}

	if err := d.metinDosya.Sync(); err != nil {
		d.metinDosya.Truncate(metinOfset)
		d.metinDosya.Sync()
		return err
	}

	vektorKaydi := make([]byte, 8+vektor.Bayt)
	binary.LittleEndian.PutUint64(vektorKaydi[:8], id)
	copy(vektorKaydi[8:], v)

	n, err = d.vektorDosya.WriteAt(vektorKaydi, vektorOfset)
	if err != nil || n != len(vektorKaydi) {
		d.vektorDosya.Truncate(vektorOfset)
		d.vektorDosya.Sync()
		d.metinDosya.Truncate(metinOfset)
		d.metinDosya.Sync()
		if err != nil {
			return err
		}
		return syscall.EIO
	}

	if err := d.vektorDosya.Sync(); err != nil {
		d.vektorDosya.Truncate(vektorOfset)
		d.vektorDosya.Sync()
		d.metinDosya.Truncate(metinOfset)
		d.metinDosya.Sync()
		return err
	}

	yeniMmap, err := unix.Mmap(
		int(d.vektorDosya.Fd()),
		0,
		int(vektorOfset+int64(len(vektorKaydi))),
		unix.PROT_READ,
		unix.MAP_SHARED,
	)
	if err != nil {
		d.vektorDosya.Truncate(vektorOfset)
		d.vektorDosya.Sync()
		d.metinDosya.Truncate(metinOfset)
		d.metinDosya.Sync()
		return err
	}

	if len(d.mmapAlan) > 0 {
		if err := unix.Munmap(d.mmapAlan); err != nil {
			unix.Munmap(yeniMmap)
			d.vektorDosya.Truncate(vektorOfset)
			d.vektorDosya.Sync()
			d.metinDosya.Truncate(metinOfset)
			d.metinDosya.Sync()
			return err
		}
	}

	d.mmapAlan = yeniMmap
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
	n, err := d.metinDosya.ReadAt(baslik, ofset)
	if err != nil {
		return "", false, err
	}
	if n != len(baslik) {
		return "", false, syscall.EIO
	}

	uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
	beklenenCRC := binary.LittleEndian.Uint32(baslik[12:16])

	metin := make([]byte, int(uzunluk))
	n, err = d.metinDosya.ReadAt(metin, ofset+16)
	if err != nil {
		return "", false, err
	}
	if n != len(metin) {
		return "", false, syscall.EIO
	}

	if crc32.ChecksumIEEE(metin) != beklenenCRC {
		return "", false, os.ErrInvalid
	}

	return string(metin), true, nil
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	d.kilit.RLock()
	defer d.kilit.RUnlock()

	if len(sorgu) != vektor.Boyut {
		return nil, os.ErrInvalid
	}

	if k <= 0 || len(d.mmapAlan) == 0 {
		return []vektor.Sonuc{}, nil
	}

	kayitBoyutu := 8 + vektor.Bayt
	sonuclar := make([]vektor.Sonuc, 0)

	// İlk aşama: Mmap üzerinden vektörleri tara.
	// Bu aşamada metin dosyasına erişme.
	for ofset := 0; ofset+kayitBoyutu <= len(d.mmapAlan); ofset += kayitBoyutu {
		kayit := d.mmapAlan[ofset : ofset+kayitBoyutu]

		id := binary.LittleEndian.Uint64(kayit[:8])

		vektorVerisi, err := vektor.Coz(kayit[8:])
		if err != nil {
			return nil, err
		}

		if _, bulundu := d.ofsetler[id]; !bulundu {
			continue
		}

		sonuclar = append(sonuclar, vektor.Sonuc{
			ID:   id,
			Skor: vektor.IcCarpim(sorgu, vektorVerisi),
		})
	}

	// İkinci aşama: En iyi k sonucu seç.
	sonuclar = vektor.EnIyiK(sonuclar, k)

	// Üçüncü aşama: Yalnızca seçilen sonuçların metinlerini oku.
	for i := range sonuclar {
		ofset := d.ofsetler[sonuclar[i].ID]

		baslik := make([]byte, 16)
		n, err := d.metinDosya.ReadAt(baslik, ofset)
		if err != nil {
			return nil, err
		}
		if n != len(baslik) {
			return nil, syscall.EIO
		}

		uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
		beklenenCRC := binary.LittleEndian.Uint32(baslik[12:16])

		metin := make([]byte, int(uzunluk))
		n, err = d.metinDosya.ReadAt(metin, ofset+16)
		if err != nil {
			return nil, err
		}
		if n != len(metin) {
			return nil, syscall.EIO
		}

		if crc32.ChecksumIEEE(metin) != beklenenCRC {
			return nil, os.ErrInvalid
		}

		sonuclar[i].Metin = string(metin)
	}

	return sonuclar, nil
}

func (d *DiskDepo) Sayi() int {
	d.kilit.RLock()
	defer d.kilit.RUnlock()

	return len(d.ofsetler)
}

func (d *DiskDepo) Kapat() error {
	d.kilit.Lock()
	defer d.kilit.Unlock()

	var ilkHata error

	if len(d.mmapAlan) > 0 {
		if err := unix.Munmap(d.mmapAlan); err != nil {
			ilkHata = err
		}
		d.mmapAlan = nil
	}

	if err := d.metinDosya.Close(); err != nil && ilkHata == nil {
		ilkHata = err
	}

	if err := d.vektorDosya.Close(); err != nil && ilkHata == nil {
		ilkHata = err
	}

	return ilkHata
}
