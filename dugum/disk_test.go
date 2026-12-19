package dugum

import (
	"testing"

	"vektordeposu/vektor"
)

func TestDiskDepoKaydetGetir(t *testing.T) {
	klasor := t.TempDir()

	d, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Kapat()

	v := make([]float32, vektor.Boyut)
	v[0] = 1

	err = d.Kaydet(1, "Merhaba dünya", vektor.Kodla(v))
	if err != nil {
		t.Fatal(err)
	}

	metin, bulundu, err := d.Getir(1)
	if err != nil {
		t.Fatal(err)
	}
	if !bulundu {
		t.Fatal("Kayıt bulunamadı")
	}
	if metin != "Merhaba dünya" {
		t.Fatalf("Beklenen metin farklı: %q", metin)
	}
}
func TestDiskDepoAyniID(t *testing.T) {
	klasor := t.TempDir()

	d, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Kapat()

	v := make([]float32, vektor.Boyut)

	if err := d.Kaydet(1, "İlk kayıt", vektor.Kodla(v)); err != nil {
		t.Fatal(err)
	}

	if err := d.Kaydet(1, "İkinci kayıt", vektor.Kodla(v)); err != nil {
		t.Fatal(err)
	}

	metin, bulundu, err := d.Getir(1)
	if err != nil {
		t.Fatal(err)
	}
	if !bulundu || metin != "İlk kayıt" {
		t.Fatalf("Beklenmeyen kayıt: %q", metin)
	}

	if d.Sayi() != 1 {
		t.Fatalf("Kayıt sayısı 1 olmalı, gelen: %d", d.Sayi())
	}
}
func TestDiskDepoYenidenAc(t *testing.T) {
	klasor := t.TempDir()

	d, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}

	v := make([]float32, vektor.Boyut)
	v[0] = 1

	if err := d.Kaydet(5, "Kalıcı kayıt", vektor.Kodla(v)); err != nil {
		t.Fatal(err)
	}

	if err := d.Kapat(); err != nil {
		t.Fatal(err)
	}

	d, err = AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Kapat()

	metin, bulundu, err := d.Getir(5)
	if err != nil {
		t.Fatal(err)
	}
	if !bulundu || metin != "Kalıcı kayıt" {
		t.Fatalf("Kayıt geri yüklenemedi: %q", metin)
	}
}
func TestDiskDepoAra(t *testing.T) {
	klasor := t.TempDir()

	d, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Kapat()

	v1 := make([]float32, vektor.Boyut)
	v1[0] = 1

	v2 := make([]float32, vektor.Boyut)
	v2[1] = 1

	if err := d.Kaydet(1, "Birinci", vektor.Kodla(v1)); err != nil {
		t.Fatal(err)
	}
	if err := d.Kaydet(2, "İkinci", vektor.Kodla(v2)); err != nil {
		t.Fatal(err)
	}

	sonuclar, err := d.Ara(v1, 2)
	if err != nil {
		t.Fatal(err)
	}

	if len(sonuclar) != 2 {
		t.Fatalf("2 sonuç bekleniyordu, gelen: %d", len(sonuclar))
	}

	if sonuclar[0].ID != 1 {
		t.Fatalf("İlk sonuç ID 1 olmalı, gelen: %d", sonuclar[0].ID)
	}

	if sonuclar[0].Metin != "Birinci" {
		t.Fatalf("Metin yanlış: %q", sonuclar[0].Metin)
	}
}
