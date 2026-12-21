package koordinator

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"hash/fnv"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"vektordeposu/kumepb"
	"vektordeposu/vektor"
)

// Yerlesim, kayıtların hangi düğümlerde saklanacağına karar veren ve kayıtları
// o düğümlerden geri toplayan katmandır. İstemci sunucusu (sunucu.go) yalnızca
// bu arayüzü kullanmaktadır; kume.conf'taki YERLESIM değeriyle seçilmektedir:
//
//	YERLESIM=basit   BasitYerlesim (basit_yerlesim.go): hazır, geçici
//	YERLESIM=shard   ShardYerlesim (aşağıda): Görev B
type Yerlesim interface {
	// Ekle, kaydı R düğüme yazmaktadır. nil döndüyse kayıt R düğümde fsync ile
	// yazılmış ve katalog da diske fsync ile yazılmıştır ("OK bir sözdür").
	// Hatalar: ErrVar, ErrYetersizKopya.
	Ekle(ctx context.Context, id uint64, metin string, v []byte) error

	// Getir, kaydın metnini kopyaların bulunduğu düğümlerden okumaktadır.
	// Hatalar: ErrBulunamadi (katalogda yok), ErrErisilemez (bütün kopyalar ölü).
	Getir(ctx context.Context, id uint64) (string, error)

	// Sor, soru vektörüne en yakın k kaydı bulmaktadır. cevapVeren/sorgulanan,
	// istemciye "RESULTS n 4/5" biçiminde bildirilmektedir.
	Sor(ctx context.Context, v []byte, k int) (sonuclar []vektor.Sonuc, cevapVeren, sorgulanan int, err error)

	// Toplam, katalogdaki kayıt sayısıdır (STATS çıktısının TOPLAM satırı).
	Toplam() int
}

var (
	ErrVar           = errors.New("VAR")
	ErrYetersizKopya = errors.New("YETERSIZ_KOPYA")
	ErrBulunamadi    = errors.New("NOT_FOUND")
	ErrErisilemez    = errors.New("ERISILEMEZ")
	ErrYapilmadi     = errors.New("henüz yazılmadı")
)

type ShardYerlesim struct {
	kume  *Kume
	kopya int    // R
	veri  string // katalog.log'un klasörü

	katalogYol string
	katalogDos *os.File

	mu      sync.RWMutex
	katalog map[uint64][]uint32 // id -> [dugumID1, dugumID2, ...]
	eklenen map[uint64]bool     // eşzamanlı ADD çakışmasını önlemek için
	yazMu   sync.Mutex          // katalog.log yazma kilidi
}

// YeniShardYerlesim, katalog.log'u diskten yükleyip yerleşimi hazırlamaktadır.
func YeniShardYerlesim(kume *Kume, kopya int, veri string) (*ShardYerlesim, error) {
	if kopya < 1 {
		kopya = 2
	}
	if err := os.MkdirAll(veri, 0o755); err != nil {
		return nil, err
	}
	y := &ShardYerlesim{
		kume:       kume,
		kopya:      kopya,
		veri:       veri,
		katalogYol: filepath.Join(veri, "katalog.log"),
		katalog:    make(map[uint64][]uint32),
		eklenen:    make(map[uint64]bool),
	}
	if err := y.katalogYukle(); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(y.katalogYol, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	y.katalogDos = f
	return y, nil
}

// katalogYukle, koordinatör yeniden başladığında katalog.log'daki kayıtları belleğe alır.
func (y *ShardYerlesim) katalogYukle() error {
	f, err := os.Open(y.katalogYol)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()

	tarayici := bufio.NewScanner(f)
	for tarayici.Scan() {
		parcalar := strings.Fields(tarayici.Text())
		if len(parcalar) < 2 {
			continue
		}
		id, err := strconv.ParseUint(parcalar[0], 10, 64)
		if err != nil {
			continue
		}
		dugumler := make([]uint32, 0, len(parcalar)-1)
		for _, p := range parcalar[1:] {
			did, err := strconv.ParseUint(p, 10, 32)
			if err != nil {
				continue
			}
			dugumler = append(dugumler, uint32(did))
		}
		if len(dugumler) > 0 {
			y.katalog[id] = dugumler
		}
	}
	return tarayici.Err()
}

// katalogaYaz, "id dugum1 dugum2\n" satırını katalog.log'un sonuna ekler ve fsync yapar.
func (y *ShardYerlesim) katalogaYaz(id uint64, dugumler []uint32) error {
	var sb strings.Builder
	sb.WriteString(strconv.FormatUint(id, 10))
	for _, did := range dugumler {
		sb.WriteByte(' ')
		sb.WriteString(strconv.FormatUint(uint64(did), 10))
	}
	sb.WriteByte('\n')

	y.yazMu.Lock()
	defer y.yazMu.Unlock()
	if _, err := y.katalogDos.WriteString(sb.String()); err != nil {
		return err
	}
	return y.katalogDos.Sync()
}

// hashID, id'yi 64-bit FNV-1a ile dengeli bir sayıya çevirir.
func hashID(id uint64) uint64 {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], id)
	h := fnv.New64a()
	_, _ = h.Write(b[:])
	return h.Sum64()
}

// siraliCanlilar, canlı düğümleri ID'ye göre sıralı döndürür.
func (y *ShardYerlesim) siraliCanlilar() []Uye {
	canlilar := y.kume.CanliUyeler()
	sort.Slice(canlilar, func(i, j int) bool {
		return canlilar[i].ID < canlilar[j].ID
	})
	return canlilar
}

func (y *ShardYerlesim) Ekle(ctx context.Context, id uint64, metin string, v []byte) error {
	// 1. Aynı id zaten katalogda mı veya şu an eşzamanlı ekleniyor mu?
	y.mu.Lock()
	if _, var_ := y.katalog[id]; var_ || y.eklenen[id] {
		y.mu.Unlock()
		return ErrVar
	}
	y.eklenen[id] = true
	y.mu.Unlock()

	defer func() {
		y.mu.Lock()
		delete(y.eklenen, id)
		y.mu.Unlock()
	}()

	// 2. Canlı düğüm sayısı R'den azsa hemen reddet.
	canlilar := y.siraliCanlilar()
	if len(canlilar) < y.kopya {
		return ErrYetersizKopya
	}

	// 3. Aday düğüm sırasını hash(id) ile belirle (yük dengesi için).
	baslangic := int(hashID(id) % uint64(len(canlilar)))
	adaylar := make([]uint32, 0, len(canlilar))
	for i := 0; i < len(canlilar); i++ {
		adaylar = append(adaylar, canlilar[(baslangic+i)%len(canlilar)].ID)
	}

	type yazmaSonuc struct {
		dugumID uint32
		ok      bool
	}

	yazilanlar := make([]uint32, 0, y.kopya)
	siradaki := 0

	// 4. R adet onay toplanana kadar paralel Kaydet istekleri gönder (3 sn zaman aşımı).
	for len(yazilanlar) < y.kopya && siradaki < len(adaylar) {
		gereken := y.kopya - len(yazilanlar)
		if gereken > len(adaylar)-siradaki {
			gereken = len(adaylar) - siradaki
		}

		ch := make(chan yazmaSonuc, gereken)
		for i := 0; i < gereken; i++ {
			did := adaylar[siradaki+i]
			go func(dugumID uint32) {
				c, err := y.kume.Istemci(dugumID)
				if err != nil {
					ch <- yazmaSonuc{dugumID: dugumID, ok: false}
					return
				}
				istekCtx, iptal := context.WithTimeout(ctx, 3*time.Second)
				defer iptal()
				_, err = c.Kaydet(istekCtx, &kumepb.KaydetIstek{Id: id, Metin: metin, Vektor: v})
				ch <- yazmaSonuc{dugumID: dugumID, ok: err == nil}
			}(did)
		}
		siradaki += gereken

		for i := 0; i < gereken; i++ {
			s := <-ch
			if s.ok {
				yazilanlar = append(yazilanlar, s.dugumID)
			}
		}
	}

	if len(yazilanlar) < y.kopya {
		return ErrYetersizKopya
	}
	if len(yazilanlar) > y.kopya {
		yazilanlar = yazilanlar[:y.kopya]
	}

	// 5. Önce katalog.log'a yaz + fsync, sonra bellekteki kataloğa ekle.
	if err := y.katalogaYaz(id, yazilanlar); err != nil {
		return err
	}
	y.mu.Lock()
	y.katalog[id] = yazilanlar
	y.mu.Unlock()
	return nil
}

func (y *ShardYerlesim) Getir(ctx context.Context, id uint64) (string, error) {
	y.mu.RLock()
	dugumler, ok := y.katalog[id]
	y.mu.RUnlock()
	if !ok {
		return "", ErrBulunamadi
	}

	// Canlı olan kopyaları öne al, ölü olanları sona bırak.
	canli := make([]uint32, 0, len(dugumler))
	diger := make([]uint32, 0, len(dugumler))
	for _, did := range dugumler {
		if u, var_ := y.kume.Uye(did); var_ && u.Canli {
			canli = append(canli, did)
		} else {
			diger = append(diger, did)
		}
	}
	sirali := append(canli, diger...)

	// Her kopyayı 1 sn zaman aşımıyla sırayla dene.
	for _, did := range sirali {
		c, err := y.kume.Istemci(did)
		if err != nil {
			continue
		}
		istekCtx, iptal := context.WithTimeout(ctx, time.Second)
		g, err := c.Getir(istekCtx, &kumepb.GetirIstek{Id: id})
		iptal()
		if err == nil && g.Bulundu {
			return g.Metin, nil
		}
	}
	return "", ErrErisilemez
}

func (y *ShardYerlesim) Sor(ctx context.Context, v []byte, k int) ([]vektor.Sonuc, int, int, error) {
	canlilar := y.kume.CanliUyeler()
	if len(canlilar) == 0 {
		return nil, 0, 0, nil
	}

	type araSonuc struct {
		sonuclar []vektor.Sonuc
		ok       bool
	}
	ch := make(chan araSonuc, len(canlilar))

	// Bütün canlı düğümlere PARALEL sor (2 sn zaman aşımı).
	for _, u := range canlilar {
		go func(dugumID uint32) {
			c, err := y.kume.Istemci(dugumID)
			if err != nil {
				ch <- araSonuc{ok: false}
				return
			}
			istekCtx, iptal := context.WithTimeout(ctx, 2*time.Second)
			defer iptal()
			a, err := c.Ara(istekCtx, &kumepb.AraIstek{Vektor: v, K: uint32(k)})
			if err != nil {
				ch <- araSonuc{ok: false}
				return
			}
			liste := make([]vektor.Sonuc, 0, len(a.Sonuclar))
			for _, s := range a.Sonuclar {
				liste = append(liste, vektor.Sonuc{ID: s.Id, Skor: s.Skor, Metin: s.Metin})
			}
			ch <- araSonuc{sonuclar: liste, ok: true}
		}(u.ID)
	}

	cevapVeren := 0
	tekil := make(map[uint64]vektor.Sonuc)

	for i := 0; i < len(canlilar); i++ {
		c := <-ch
		if !c.ok {
			continue
		}
		cevapVeren++
		for _, s := range c.sonuclar {
			y.mu.RLock()
			_, katalogda := y.katalog[s.ID]
			y.mu.RUnlock()
			if !katalogda {
				continue
			}
			if mevcut, var_ := tekil[s.ID]; !var_ || s.Skor > mevcut.Skor {
				tekil[s.ID] = s
			}
		}
	}

	hepsi := make([]vektor.Sonuc, 0, len(tekil))
	for _, s := range tekil {
		hepsi = append(hepsi, s)
	}
	return vektor.EnIyiK(hepsi, k), cevapVeren, len(canlilar), nil
}

func (y *ShardYerlesim) Toplam() int {
	y.mu.RLock()
	defer y.mu.RUnlock()
	return len(y.katalog)
}

func (y *ShardYerlesim) Kapat() error {
	y.yazMu.Lock()
	defer y.yazMu.Unlock()
	if y.katalogDos == nil {
		return nil
	}
	err := y.katalogDos.Close()
	y.katalogDos = nil
	return err
}