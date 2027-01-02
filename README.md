

# Dağıtık Vektör Deposu — Şablon

Sistem Programlama 2026–2027 dönem ödevinin şablon reposudur. Ödevin bütün ayrıntıları (mimari, görevler, testler, puanlama, takvim) ödev metninde anlatılmaktadır. Bu dosyada yalnızca şablonun nasıl çalıştırıldığı yer almaktadır.

### 📄 [Ödev metni için tıklayınız](odev/ODEV-METNI.md)

- [Ödevin akışı: bir cümle sisteme nasıl girer, bir soru nasıl cevaplanır?](odev/ODEV-AKISI.md)
- [Uygulama: ödevdeki sistem çağrılarının C ve Go örnekleri](uygulama/README.md)

Şablon ilk günden uçtan uca çalışmaktadır: küme kurulmakta, masallar yüklenmekte, sorular anlamca aranmakta ve dil modeli cevap üretmektedir. Ancak kayıtlar yalnızca bellekte ve tek kopya tutulmaktadır; bir düğüm `kill -9` ile öldürüldüğünde kayıtlar kaybolmaktadır. Bu eksikleri gidermek sizin görevinizdir.

## Repo nasıl kullanılmalıdır?

- Bu repo, grubun **yalnızca bir üyesi** tarafından fork'lanmalıdır (sağ üstteki **Fork** düğmesi). Diğer üyeler bu fork'a collaborator olarak eklenmeli (Settings → Collaborators) ve bütün grup aynı fork üzerinde çalışmalıdır.
- Biten ödev, fork'un `main` dalına **push** edilmeli ya da dallardan pull request açılarak fork'un içinde **merge** edilmelidir. Şablon repoya (`Omu-Ceng-Research/vektor-deposu`) pull request açılmamalıdır.
- Teslim, fork'un `main` dalına konan `v1.0` etiketiyle, en geç **3 Ocak 2027 Pazar 23.59** yapılmaktadır (ayrıntılar: [ödev metni, 11.1](odev/ODEV-METNI.md#111-teslim)).
- 3 ve 4 kişilik gruplar için önerilen iş bölümü ve haftalık plan [ödev metninin 10. bölümünde](odev/ODEV-METNI.md#10-çalışma-takvimi-ve-iş-bölümü) verilmektedir.

```bash
git clone https://github.com/<fork-sahibi>/vektor-deposu
cd vektor-deposu
# ... çalışma ...
git push origin main
git tag v1.0 && git push origin v1.0      # teslim
```

## İçindekiler

| Bileşen | Dosya | Durum |
|---|---|---|
| Küme üyeliği: katılım, kalp atışı, CANLI/OLU | `koordinator/kume.go`, `dugum/uyelik.go` | hazır |
| gRPC arayüzü ve üretilmiş kodu | `proto/kume.proto`, `kumepb/` | hazır |
| Düğümler arası mesaj (Selam) | `dugum/sunucu.go`, `dugum/uyelik.go` | hazır |
| İstemci protokolü (ADD, GET, ASK, ANSWER, STATS, QUIT) | `koordinator/protokol.go`, `koordinator/sunucu.go` | hazır |
| Embedding modeli (çocuk process, pipe) | `koordinator/embedder.go`, `cmd/sahte-embedder` | hazır |
| Dil modeli ile cevap üretme | `koordinator/uretici.go` | hazır |
| Tek komutla çalıştırma | `docker-compose.yml`, `Dockerfile`, `.env` | hazır |
| Ölçüm ve test araçları (`yuk`, `onbellek`, `strace-dugum.sh`) | `cmd/yuk`, `cmd/onbellek`, `scripts/strace-dugum.sh` | hazır |
| **Görev A:** sistem çağrılarıyla diske yazma | `dugum/disk.go` | **★ sizin** |
| **Görev B:** shard koordinasyonu, katalog | `koordinator/yerlesim.go` | **★ sizin** |
| Çökme testi scripti | `scripts/cokme-testi.sh` | **★ sizin** |
| Geçici yerine-koyucular | `dugum/bellek.go`, `koordinator/basit_yerlesim.go` | hazır, sonra kullanılmayacak |

## 1. Gereksinimler

- Docker Desktop (Windows, macOS) ya da Docker Engine (Linux)
- `go-baslangic` reposundaki ortam. İmajlar ilk çalıştırmada kendiliğinden indirilmektedir (toplam yaklaşık 2,5 GB, bir kez).
- Docker Desktop'ta en az 4 GB bellek ayrılmış olmalıdır (Settings → Resources).

## 2. Tek komutla çalıştırma

Repo klasöründe:

```bash
docker compose up --build
```

1 koordinatör (gerçek embedding modeliyle), 5 depolama düğümü ve dil modeli başlamaktadır. Düğümler kendiliğinden kümeye katılmakta ve birbirlerine selam göndermektedir. Durdurmak için Ctrl+C'ye basınız.

Arka planda çalıştırmak ve günlükleri izlemek için:

```bash
docker compose up --build -d
docker compose logs -f koordinator
docker compose logs -f dugum
```

## 3. Masalınızı yükleme ve soru sorma

Grubunuza verilen `grup-NN.txt` dosyasını `veri/` klasörüne kopyalayınız. Sonra:

```bash
docker compose exec koordinator bash /kod/scripts/yukle.sh /kod/veri/grup-NN.txt

docker compose exec koordinator bash /kod/scripts/sor.sh "ASK 3 Kahramanın atının adı neydi?"

docker compose exec koordinator bash /kod/scripts/sor.sh "ANSWER 5 Kahramanın atının adı neydi?"

docker compose exec koordinator bash /kod/scripts/sor.sh STATS
```

Masalınız gelene kadar `veri/ornek-masal.txt` dosyası kullanılabilir; örnek sorular ve beklenen cevaplar `veri/ornek-sorular.txt` dosyasındadır.

Bütün soruları tek seferde sormak ve beklenen cevabın bulunup bulunmadığını görmek için:

```bash
docker compose exec koordinator yuk soru-testi /kod/veri/ornek-sorular.txt          # yalnızca ASK
docker compose exec koordinator yuk soru-testi -answer /kod/veri/ornek-sorular.txt  # ANSWER da (yavaş)
```

Hazır `BellekDepo` ile 25 sorunun 21'inde doğru cümle ilk 5 sonuç içinde gelmektedir. Kendi kodunuzla da aynı sonuç alınmalıdır. Kendi masalınız için aynı biçimde (`soru<TAB>beklenen`) bir soru dosyası yazabilirsiniz.

Komutları elle yazmak için koordinatöre bağlanınız:

```bash
docker compose exec koordinator nc localhost 7000
```

Embedding modelinin metinleri nasıl sayılara çevirdiğini kümeden bağımsız görmek için:

```bash
docker compose exec koordinator vektorle /kod/veri/ornek-masal.txt
docker compose exec koordinator vektorle -sor "Değerli eşyayı kim çaldı?" /kod/veri/ornek-masal.txt
```

## 4. Kümeyle oynama

| Amaç | Komut |
|---|---|
| Düğüm sayısını 8 yapmak | `docker compose up -d --scale dugum=8` |
| 3. düğümü `kill -9` ile öldürmek | `docker kill -s KILL vektor-deposu-dugum-3` |
| 3. düğümü yeniden başlatmak | `docker start vektor-deposu-dugum-3` |
| Koordinatörü öldürmek | `docker kill -s KILL vektor-deposu-koordinator-1` |
| Embedder'ı öldürmek | `docker compose exec koordinator pkill -9 -f model-embedder` |
| 3. düğümün sistem çağrılarını izlemek | `docker compose exec --index 3 dugum sh -c 'strace -f -p $(pidof dugum)'` |
| 3. düğümün veri klasörüne bakmak | `docker compose exec --index 3 dugum ls -l /veri/dugum-3` |
| Kümeyi durdurmak (veriler kalır) | `docker compose down` |
| Kümeyi verileriyle birlikte silmek | `docker compose down -v` |

### 4.1 Ölçüm araçları

Ölçümler (ödev metni, bölüm 8) için şu araçlar hazır verilmektedir. Yük ölçümlerinde `.env` dosyasında `EMBEDDER=sahte-embedder` kullanınız; gerçek model cümle başına 30–100 ms harcadığı için sizin kodunuzun süresini gölgelemektedir.

| Amaç | Komut | Ölçüm |
|---|---|---|
| 10.000 ADD gönderip saniyedeki ADD sayısını ve gecikmeyi ölçmek | `docker compose exec koordinator yuk ekle -n 10000 -es 8` | M2 |
| 100 ASK gönderip gecikme dağılımını ölçmek | `docker compose exec koordinator yuk sor -n 100 -k 10` | M1, M4 |
| Bir düğümün sistem çağrılarını bir komut süresince saymak | `bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1` | M3 |
| Bir dosyanın yüzde kaçının sayfa önbelleğinde olduğunu görmek | `docker compose exec --index 1 dugum onbellek durum /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir dosyayı önbellekten atmak (soğuk önbellek; root gerekmez) | `docker compose exec --index 1 dugum onbellek bosalt /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir komutun süresini, CPU zamanını ve page fault sayılarını görmek | `/usr/bin/time -v <komut>` | M1, M5 |

- `yuk ekle` her seferinde aynı cümleleri üretmektedir (`-tohum`); id'ler `-ilk` ile verilmektedir. Aynı id ikinci kez gönderilirse `ERROR VAR` alınmaktadır.
- `yuk` bilgisayarınızdan da çalıştırılabilmektedir: `go run ./cmd/yuk -adres 127.0.0.1:7000 sor -n 100`.
- `onbellek bosalt`, `posix_fadvise(POSIX_FADV_DONTNEED)` ile yalnızca verilen dosyanın sayfalarını atmaktadır; `echo 3 > /proc/sys/vm/drop_caches` gibi bütün sistemi etkilememekte ve Docker Desktop'ta da çalışmaktadır. Ardından `onbellek durum` ile %0'a indiği doğrulanmalıdır.
- `strace-dugum.sh` çıktısı `strace-dugum-<no>.txt` dosyasına da yazılmaktadır. R=2 ve 5 düğümde her kayıt yalnızca 2 düğüme gittiği için seçilen düğüm isteklerin bir kısmını görmektedir.

## 5. Ayarlar

`.env` (docker compose kendiliğinden okumaktadır):

| Değişken | Değerler |
|---|---|
| `DUGUM_SAYISI` | düğüm sayısı (varsayılan 5) |
| `DEPO` | `bellek` (hazır) · `disk` (Görev A) |
| `EMBEDDER` | `model-embedder` (gerçek model) · `sahte-embedder` (testler, hızlı ve deterministik) |

`kume.conf` (koordinatör):

| Değişken | Değerler |
|---|---|
| `KOPYA` | her kaydın kaç düğümde saklanacağı, R (varsayılan 2) |
| `YERLESIM` | `basit` (hazır) · `shard` (Görev B) |

Ayar değiştirildikten sonra `docker compose up --build -d` komutunu tekrar çalıştırınız.

## 6. Geliştirme döngüsü

Kodu değiştirdikten sonra yalnızca şu komut yeterlidir; değişen imajlar yeniden derlenmekte ve değişen konteynerler yeniden başlatılmaktadır:

```bash
docker compose up --build -d
```

Docker Compose olmadan, process'ler hâlinde (strace ve `kill -9` denemeleri için en kolay yol) `go-baslangic` ortamının içinde:

```bash
bash scripts/yerel-kume.sh 3 disk        # 1 koordinatör + 3 düğüm, sahte-embedder ile
kill -9 $(cat veri/log/dugum-2.pid)
strace -f -e trace=write,fsync -p $(cat veri/log/dugum-1.pid)
bash scripts/yerel-kume.sh durdur
```

## 7. Grupta çok makineli çalıştırma

Gruplar 3–4 kişiden oluşmaktadır; sistem en az iki makinede çalıştırılmaktadır. Makineler iki türe ayrılmaktadır:

| Makine | Sayı | Çalışan | Script |
|---|---|---|---|
| Dil modeli makinesi | 1 | llama.cpp sunucusu (port 8081) | `scripts/dil-modeli.sh` |
| Küme makineleri | en az 1 | koordinatör (yalnızca birinde, port 7000/7001) ve düğümler (port 7101–7109) | `scripts/kume-makinesi.sh` |

**Her grup dil modelini kendi bilgisayarlarından birinde çalıştırmaktadır;** bölüm tarafından ortak bir dil modeli sunucusu verilmemektedir. Ekran kartı gerekmemektedir: Qwen3.5-4B (`orta`) yalnızca işlemciyle de çalışmaktadır (dizüstü bir işlemcide bir cevap yaklaşık 10–30 saniye). **Dil modeli makinesi olarak belleği en fazla olan (en az 8 GB) bilgisayarı seçiniz.** Grupta NVIDIA ekran kartlı bir bilgisayar varsa o seçilip 9B modeli (`buyuk --gpu`) kullanılabilmektedir. Grup sayısına göre dağılım şöyledir:

| Grup | Dil modeli makinesi | Küme makineleri |
|---|---|---|
| 3 kişi | A | B: koordinatör ve düğümler; C: düğümler |
| 4 kişi | A | B: koordinatör ve düğümler; C ve D: düğümler |

Dil modeli makinesi de isterse düğüm çalıştırabilmektedir (düğümler az bellek kullanmaktadır). Bütün makineler aynı ağda olmalı ve güvenlik duvarı ilgili portlara izin vermelidir.

### 7.1 Dil modeli makinesi

```bash
bash scripts/dil-modeli.sh kucuk         # Qwen3.5-0.8B, indirme yok, ~1,5 GB RAM
bash scripts/dil-modeli.sh orta          # Qwen3.5-4B, ~3 GB bir kez indirilir, ~4 GB RAM (önerilen)
bash scripts/dil-modeli.sh buyuk --gpu   # Qwen3.5-9B, ~5,7 GB, NVIDIA ekran kartıyla
```

Script modeli indirmekte (SHA-256 ile doğrulamaktadır), sunucuyu başlatmakta, bir deneme sorusu göndermekte ve koordinatör makinesinde çalıştırılacak komutu basmaktadır. Sunucu arka planda çalışmaya devam etmektedir:

```bash
bash scripts/dil-modeli.sh dene          # bir soru gönderip süresini ölçer
docker logs -f vektor-dil-modeli         # günlükler
bash scripts/dil-modeli.sh durdur
```

### 7.2 Küme makineleri

Koordinatör makinesinde (dil modeli 10.0.0.7'de çalışıyorsa):

```bash
bash scripts/kume-makinesi.sh koordinator 10.0.0.7
```

Her düğüm **ayrı bir terminalde** başlatılmaktadır; koordinatör makinesi de düğüm çalıştırabilmektedir. Koordinatörün IP'si 10.0.0.5 ise:

```bash
bash scripts/kume-makinesi.sh dugum 10.0.0.5 1     # 1. terminal
bash scripts/kume-makinesi.sh dugum 10.0.0.5 2     # 2. terminal
```

Düğümün adı makinenin IP'sinin son sayısından ve düğüm numarasından oluşmaktadır: 10.0.0.12 makinesindeki 2. düğüm `dugum-122` adını almakta ve 7102 portunu dinlemektedir. Aynı komut tekrar çalıştırıldığında düğüm aynı kimlikle ve aynı veri klasörüyle kümeye geri dönmektedir.

| Amaç | Komut |
|---|---|
| Düğümü `kill -9` ile öldürmek | `docker kill -s KILL dugum-122` |
| Düğümü düzgünce durdurmak | düğümün terminalinde Ctrl+C |
| Düğümün sistem çağrılarını izlemek | `docker exec dugum-122 sh -c 'strace -f -p $(pidof dugum)'` |
| Bu makinedeki kümeyi durdurmak | `bash scripts/kume-makinesi.sh durdur` |

Depo türü `.env` dosyasındaki `DEPO` değişkeninden alınmaktadır. IP kendiliğinden bulunamazsa (Windows/WSL'de) `ipconfig` ile bakılan adres verilmelidir:

```bash
IP=10.0.0.12 bash scripts/kume-makinesi.sh dugum 10.0.0.5 1
```

Tek başına geliştirme yaparken (dil modeli makinesine erişim yokken) koordinatör `yok` ile başlatılabilmektedir; o durumda ANSWER dışındaki bütün komutlar çalışmaktadır:

```bash
bash scripts/kume-makinesi.sh koordinator yok
```

## 8. gRPC kodunun yeniden üretilmesi

`proto/kume.proto` değiştirilirse `kumepb/` yeniden üretilmelidir. `protoc`, `protoc-gen-go` ve `protoc-gen-go-grpc` kurulu bir ortamda:

```bash
protoc --go_out=. --go_opt=module=vektordeposu --go-grpc_out=. --go-grpc_opt=module=vektordeposu proto/kume.proto
```

Değişikliğin gerekçesi README'nize yazılmalıdır.

## DiskDepo: mmap eşlemesinin genişletilmesi

`DiskDepo`, vektörleri `vektor.dat` dosyasında sabit boyutlu kayıtlar olarak saklar. Arama işlemi bu dosyanın `mmap` ile belleğe eşlenmiş alanı üzerinden yapılır.

Yeni bir vektör kaydedildiğinde önce dosyaya yazılır ve `fsync` ile diske aktarılır. Ardından dosyanın güncel boyutuna göre yeni bir `mmap` eşlemesi oluşturulur. Eski eşleme `Munmap` ile kaldırılır ve yeni eşleme kullanıma alınır.

`Ara` işlemi okuma kilidi (`RLock`), `Kaydet` işlemi ise yazma kilidi (`Lock`) kullanır. Böylece eşleme yenilenirken arama işleminin eski eşlemeye erişmesi engellenir.

## M1 — ASK Performansı

### ASK performans ölçümü

**Komut:**

```bash
docker compose exec koordinator yuk sor -n 100 -k 10
```

**Sonuçlar:**

| Ölçüt | Sonuç |
|---|---:|
| Başarılı ASK | 100 / 100 |
| Yanıt veren düğüm | 5 / 5 |
| İşlem hızı | 1.498,2 ASK/sn |
| Ortalama gecikme | 0,66 ms |

100 ASK isteğinin tamamı başarıyla tamamlanmış ve beş düğümün tamamından yanıt alınmıştır.

### Ek Ölçüm — 1.000.000 Vektörde read ve mmap Karşılaştırması

**Test ortamı:**

| Özellik | Bilgi |
|---|---|
| İşlemci | Apple M3, 8 çekirdek |
| Bellek | 8 GB |
| İşletim sistemi | macOS 26.2 |
| Disk | Dahili SSD, APFS |
| Mimari | ARM64 |
| Çalışma ortamı | Yerel macOS |

**Komut:**

```bash
go run ./cmd/m1
```

**Sonuçlar:**

| Yöntem | Ortalama süre |
|---|---:|
| read | 2,2190 saniye |
| mmap | 4,2994 saniye |

**Değerlendirme:**

Ölçüm sonuçlarına göre read yöntemi mmap yönteminden daha kısa sürede tamamlanmıştır. Read ortalama 2,2190 saniye, mmap ise 4,2994 saniye sürmüştür. Bu sonuçta read yöntemi yaklaşık 1,94 kat daha hızlıdır.

mmap ölçümünde yaklaşık 94.239 major page fault görülmüştür. Bu durum, mmap yönteminin her koşulda read yönteminden daha hızlı olmayabileceğini göstermektedir.

Bu ölçüm macOS ortamında gerçekleştirilmiştir. Linux/WSL2 ortamında soğuk önbellek karşılaştırması yapılmamıştır. Bu nedenle sonuçlar farklı işletim sistemi ve önbellek koşullarına doğrudan genellenmemelidir.

---

## M2 — 10.000 ADD Performansı

### ADD performans ölçümü

**Komut:**

```bash
docker compose exec koordinator yuk ekle -n 10000 -es 8
```

**Sonuçlar:**

| Ölçüt | Sonuç |
|---|---:|
| Başarılı ADD | 10.000 / 10.000 |
| İşlem hızı | 1.422,6 ADD/sn |
| Ortalama gecikme | 5,62 ms |

10.000 ADD isteğinin tamamı başarıyla gerçekleştirilmiştir.

### Ek Ölçüm — Kaydet İşleminde fsync ve fsync'siz Performans Karşılaştırması

**Komut:**

```bash
go test ./dugum -run '^TestM2Olcum$' -count=1 -v
```

Her yöntemde 2.000 kayıt yazılmış ve ölçüm üç kez tekrarlanmıştır.

**Sonuçlar:**

| Tekrar | Fsync açık (Kaydet/sn) | Fsync'siz (Kaydet/sn) |
|---|---:|---:|
| 1 | 172,2 | 68.326,8 |
| 2 | 174,6 | 88.013,0 |
| 3 | 173,6 | 57.129,4 |
| **Ortalama** | **173,5** | **68.962,9** |

**Değerlendirme:**

Fsync açıkken ortalama saniyede 173,5 kayıt, fsync'siz ölçümde ise saniyede 68.962,9 kayıt yazılmıştır. Fsync'siz ölçüm yaklaşık 398 kat daha yüksek işlem hızı vermiştir.

Bunun temel nedeni fsync çağrısının yazılan verilerin kalıcı depolamaya aktarılmasını beklemesidir. Fsync kullanılmadığında veriler işletim sistemi önbelleğinde kalabilir ve sistem çökmesi veya güç kesintisi durumunda kaybolabilir.

Bu nedenle fsync'siz sürüm yalnızca performans karşılaştırması amacıyla kullanılmıştır. Üretim kodunda veri kalıcılığını sağlamak için fsync korunmalıdır.

---

## M3 — Sistem Çağrıları Ölçümü

### Test yöntemi

Bir düğüm üzerinde 1.000 ADD ve ardından 100 ASK işlemi gerçekleştirilmiş, işlemler `strace -c -f` ile izlenmiştir. Ölçüm üç kez tekrarlanmıştır.

**Komut:**

```bash
bash scripts/strace-dugum.sh 1 sh -c '/usr/local/bin/yuk ekle -n 1000 -es 1 -ilk 40000000000 && /usr/local/bin/yuk sor -n 100 -k 10'
```

Tekrarlarda başlangıç ID değerleri sırasıyla `40000000000`, `40000001000` ve `40000002000` olarak değiştirilmiştir.

### Tekrar sonuçları

| Ölçüt | Tekrar 1 | Tekrar 2 | Tekrar 3 | Ortalama |
|---|---:|---:|---:|---:|
| Başarılı ADD | 1000 | 1000 | 1000 | 1000 |
| ADD hızı (ADD/sn) | 349,9 | 288,1 | 370,7 | 336,2 |
| ADD gecikmesi (ms) | 2,85 | 3,47 | 2,69 | 3,00 |
| Başarılı ASK | 100 | 100 | 100 | 100 |
| ASK hızı (ASK/sn) | 13,5 | 12,9 | 14,2 | 13,5 |
| ASK gecikmesi (ms) | 74,27 | 77,59 | 70,33 | 74,06 |
| Toplam sistem çağrısı | 50.888 | 54.004 | 52.047 | 52.313 |

Üç tekrarın tamamında 1.000 ADD ve 100 ASK işlemi başarıyla tamamlanmıştır.

### Sistem çağrısı dağılımı

Aşağıdaki tabloda üç tekrarın ortalama sistem çağrısı sayıları verilmiştir.

| Sistem çağrısı | Ortalama sayı |
|---|---:|
| futex | 18.085,7 |
| nanosleep | 8.469 |
| epoll_pwait | 4.413 |
| read | 3.107,7 |
| sched_yield | 3.119,3 |
| write | 1.609,3 |
| fsync | 797,3 |
| fstat | 797,3 |
| pwrite64 | 797,3 |
| mmap | 399 |
| munmap | 398,7 |

### Değerlendirme

Ölçümlerde en fazla kullanılan sistem çağrısı futex olmuştur. Go çalışma zamanında goroutine'lerin eşzamanlanması ve bekletilmesi için kullanılır.

nanosleep çağrıları bekleme ve zamanlama işlemlerinde, epoll_pwait çağrıları ise G/Ç olaylarının beklenmesinde kullanılır.

read ve write çağrıları veri okuma ve yazma işlemlerini, fsync yazılan verilerin kalıcı depolamaya aktarılmasını, pwrite64 ise dosyanın belirli bir konumuna yazma işlemini gerçekleştirir.

fstat dosya bilgilerini sorgularken mmap ve munmap bellek eşlemelerini oluşturma ve kaldırma işlemlerinde kullanılır. sched_yield ise işlemcinin başka bir iş parçacığına zaman tanımasına yardımcı olur.

Futex çağrısının diğer çağrılara göre yüksek olması, Go çalışma zamanının eşzamanlama mekanizmasının ölçümde önemli bir yer tuttuğunu göstermektedir.

**Ölçüm notu:** Bu testte `strace -c -f` kullanılmış ve ADD ile ASK işlemleri aynı izleme oturumunda gerçekleştirilmiştir. Sonuçlar tek düğüm üzerindeki bu test çalışmasının sistem çağrılarını göstermektedir.

## M4: Düğüm Sayısına Göre ASK 10 Süresi (Bonus Ölçüm)

- **Makine bilgisi:** macOS, Docker Desktop, işlemci: Apple M3, SSD disk.
- **Kullanılan komut:** Küme `DEPO=disk EMBEDDER=sahte-embedder` ile başlatılıp düğüm sayısı `docker stop/start` ile 5, 3 ve 1 canlı düğüme ayarlanarak `ASK 10 test sorusu` sorgusu TCP üzerinden (port 7000) 3'er kez ölçülmüştür (toplam 330 benzersiz kayıt):

```bash
for r in 1 2 3; do
  python3 -c '
import socket, time

t0 = time.perf_counter()

with socket.create_connection(("127.0.0.1", 7000), timeout=5) as s:
    s.sendall(b"ASK 10 test sorusu\nQUIT\n")
    s.recv(4096)

print(f"Tekrar {'"$r"'}: {(time.perf_counter()-t0)*1000:.2f} ms")
'
done
```

| Düğüm Sayısı | Tekrar 1 | Tekrar 2 | Tekrar 3 | Ortalama | Isınma Hariç Ort. |
|---|---:|---:|---:|---:|---:|
| 1 Düğüm | 8.34 ms | 6.62 ms | 5.79 ms | 6.92 ms | 6.21 ms |
| 3 Düğüm | 10.97 ms | 6.40 ms | 6.96 ms | 8.11 ms | 6.68 ms |
| 5 Düğüm | 25.35 ms | 6.79 ms | 7.32 ms | 13.15 ms | 7.06 ms |

**Yorum:** Veri seti küçük olduğu için arama süresi yerine ağ/gRPC gidiş-dönüş ve koordinatör birleştirme maliyeti baskındır. İlk istekteki ısınma hariç tutulduğunda düğüm sayısı 1'den 5'e çıkmasına rağmen ortalama süre yalnızca yaklaşık `0.85 ms` artmıştır. Bu durum paralel scatter-gather yaklaşımının beklentiyi karşıladığını ve ölçeklenebilir şekilde çalıştığını göstermektedir.

## M5 — Bonus Disk Yazma ve mmap Karşılaştırmaları

### 1. Disk yazma karşılaştırmaları

10.000 kayıtla yapılan ölçümlerde her yöntem üç kez çalıştırılmış ve ortalama süre hesaplanmıştır.

#### Deney ortamı

- İşletim sistemi: Linux WSL2, x86_64
- İşlemci: Intel Pentium Silver N5000 @ 1.10 GHz
- İşlemci sayısı: 4
- Disk: WSL2 sanal diskleri
- Çalıştırma: WSL2 terminali, Docker kullanılmadan

#### write ve writev

| Yöntem | 1. ölçüm | 2. ölçüm | 3. ölçüm | Ortalama |
|---|---:|---:|---:|---:|
| İki write + fsync | 0,507 | 0,326 | 0,172 | 0,335 sn |
| writev + fsync | 0,175 | 0,223 | 0,367 | 0,255 sn |

#### fsync ve fdatasync

| Yöntem | 1. ölçüm | 2. ölçüm | 3. ölçüm | Ortalama |
|---|---:|---:|---:|---:|
| İki write + fsync | 0,507 | 0,326 | 0,172 | 0,335 sn |
| İki write + fdatasync | 0,165 | 0,707 | 0,164 | 0,345 sn |

#### fallocate karşılaştırması

| Yöntem | 1. ölçüm | 2. ölçüm | 3. ölçüm | Ortalama |
|---|---:|---:|---:|---:|
| İki write + fsync + fallocate | 0,676 | 0,550 | 0,181 | 0,469 sn |
| writev + fsync + fallocate | 0,103 | 0,138 | 0,162 | 0,134 sn |

fallocate işlemi süre ölçümünden önce yapıldığı için tabloda bu işlemin süresi bulunmamaktadır. fdatasync + fallocate kombinasyonu ölçülmemiştir.

#### Değerlendirme

writev, fallocate kullanılmayan ölçümde daha düşük ortalama süre vermiştir. fdatasync, bu deneyde fsync'ten daha hızlı çıkmamıştır. fallocate sonuçları kullanılan yazma yöntemine göre değişmiştir. Tekrarlar arasındaki süre farklılıkları nedeniyle kesin bir performans üstünlüğü çıkarılamaz. WSL2 sanallaştırması, önbellek ve sistem yükü sonuçları etkilemiş olabilir.

### 2. mmap arama ve madvise karşılaştırmaları

200.000 vektör içeren yaklaşık 309 MB boyutundaki `/tmp/v.dat` dosyası kullanılmıştır. Her yöntem üç kez çalıştırılmış ve sürelerin aritmetik ortalaması alınmıştır.

Komut örnekleri:

```bash
./ara-m5 mmap /tmp/v.dat
./ara-m5 mmap /tmp/v.dat seq
./ara-m5 mmap /tmp/v.dat willneed
./ara-m5 mmap /tmp/v.dat soguk
./ara-m5 mmap /tmp/v.dat soguk seq
./ara-m5 mmap /tmp/v.dat soguk willneed
```

| Yöntem | Önbellek | 1. ölçüm | 2. ölçüm | 3. ölçüm | Ortalama |
|---|---|---:|---:|---:|---:|
| Normal mmap | Sıcak | 1,381 | 0,810 | 0,758 | 0,983 sn |
| MADV_SEQUENTIAL | Sıcak | 0,771 | 0,752 | 0,667 | 0,730 sn |
| MADV_WILLNEED | Sıcak | 5,851 | 0,816 | 2,358 | 3,008 sn |
| Normal mmap | Soğuk | 1,085 | 0,760 | 0,786 | 0,877 sn |
| MADV_SEQUENTIAL | Soğuk | 3,694 | 0,668 | 0,743 | 1,702 sn |
| MADV_WILLNEED | Soğuk | 0,778 | 0,937 | 0,916 | 0,877 sn |

Süreler saniye cinsindendir.

#### Değerlendirme

- Sıcak önbellekte MADV_SEQUENTIAL ortalama arama süresini normal mmap ölçümüne göre yaklaşık %25,7 azaltmıştır.
- Soğuk önbellekte MADV_SEQUENTIAL sonuçları değişkenlik göstermiştir. İlk ölçüm diğer iki ölçümden belirgin biçimde yüksektir.
- MADV_WILLNEED sıcak önbellekte daha iyi sonuç vermemiştir. Soğuk önbellekte normal mmap ile aynı ortalama süre ölçülmüştür.
- Ölçümlerde major page fault sayısı 0 olarak raporlanmıştır.
- İlk çalıştırmalardaki süre farklılıkları ve önbellek davranışı sonuçları etkilemiştir. madvise seçenekleri performansı her koşulda artırmamaktadır.

### 3. Test ortamı

| Özellik | Bilgi |
|---|---|
| İşlemci | Intel Pentium Silver N5000 @ 1.10 GHz |
| CPU sayısı | 4 |
| İşletim sistemi | Linux (WSL2) |
| Kernel | 6.18.58.1-microsoft-standard-WSL2 |
| Mimari | x86_64 |
| Çalışma ortamı | Windows üzerinde Ubuntu / WSL2 |
| Disk | WSL2 sanal diskleri |

**Ölçüm notu:** Sonuçlar kullanılan donanım, işletim sistemi, disk ve sayfa önbelleği durumuna bağlı olarak değişebilir. WSL2 ortamındaki sanal disk ölçümleri fiziksel disk performansını doğrudan temsil etmez.

## T1 ve 6.1 Dağılım Analizi (R=2, 5 Düğüm, 10.000 ADD)

### Dağılım (`STATS` Çıktısı)

```text
DUGUM 1 172.18.0.3:7100 CANLI 4019
DUGUM 2 172.18.0.5:7100 CANLI 4023
DUGUM 3 172.18.0.6:7100 CANLI 3983
DUGUM 4 172.18.0.7:7100 CANLI 3981
DUGUM 5 172.18.0.8:7100 CANLI 3994
TOPLAM 10000
```

### 6.1 Ölçütü Hesabı ve Değerlendirme

Toplam özgün kayıt: 10.000

Toplam kopya (R=2): 4019 + 4023 + 3983 + 3981 + 3994 = 20.000

Beklenen ortalama (düğüm başına): 20.000 / 5 = 4.000

Düğüm bazlı sapmalar:

- Düğüm 1: 4019 (+19 / +%0,48)
- Düğüm 2: 4023 (+23 / +%0,58)
- Düğüm 3: 3983 (-17 / -%0,43)
- Düğüm 4: 3981 (-19 / -%0,48)
- Düğüm 5: 3994 (-6 / -%0,15)

En büyük sapma: Düğüm 2 (4023) → +23 kayıt (%0,58)

**Sonuç:** Dağılım 6.1'deki ölçüte uygundur.

## T2 ve T3 — Otomatik Çökme ve Kurtarma Testi Sonucu (`scripts/cokme-testi.sh`)

> **T2 Geçme koşulu:** 1 düğüm `kill -9` sonrası `GET` ve `ASK 10` sonuçları çökmeden öncekiyle aynı döner.

> **T3 Geçme koşulu:** `ADD` yükü sürerken rastgele 1 düğüm `kill -9` ve yeniden başlatma sonrası kayıtlar okunabilir ve küme tutarlı açılır.

**Test çıktısı:**

```text
$ ./scripts/cokme-testi.sh

==> T2 testi basliyor...
T2 (1 dugum kill -9, 100 GET + 5 ASK):  GECTI

==> T3 testi basliyor...
T3 (yuk altinda kill -9 ve yeniden baslatma): GECTI
```

---

### T4 — 5.000 ADD Sonrası Koordinatör `kill -9`, Yeniden Başlatma

> **Geçme koşulu:** 5.000 `id`'nin hepsi `GET` ile okunabilir, yeni `ADD`'ler devam eder.

#### Koordinatör Çökme, Yeniden Başlatma ve Doğrulama Çıktısı

```text
$ docker kill -s KILL vektor-deposu-koordinator-1

vektor-deposu-koordinator-1

$ docker compose start koordinator

[+] start 1/1
 ✔ Container vektor-deposu-koordinator-1 Started

$ echo "STATS" | nc localhost 7000

DUGUM 1 172.18.0.4:7100 CANLI 1998
DUGUM 2 172.18.0.5:7100 CANLI 1985
DUGUM 3 172.18.0.6:7100 CANLI 2000
DUGUM 4 172.18.0.7:7100 CANLI 2016
DUGUM 5 172.18.0.8:7100 CANLI 2001
TOPLAM 5000

$ echo "GET 1000000" | nc localhost 7000

TEXT Köyün ebesi 33. gün bağ evinde gümüş bir yüzük hediye etti.

$ echo "GET 1004999" | nc localhost 7000

TEXT Kalenin muhafızı 332. gün bağ evinde eski bir harita buldu.

$ echo "ADD 9999999 T4 kurtarma sonrasi yeni kayit" | nc localhost 7000

OK

$ echo "GET 9999999" | nc localhost 7000

TEXT T4 kurtarma sonrasi yeni kayit
```

---

### T5 — Tek Düğüm, 1.000.000 Vektör (~1,5 GB)

> **Geçme koşulu:** `ASK 10` sıcak önbellekte **2 saniyenin altında** döner.

#### Test Çıktısı (`cmd/t5`)

```text
$ go run ./cmd/t5

DiskDepo aciliyor...
DiskDepo acildi (3.562s). Kayit sayisi: 1000000

Donen sonuc: 10

ASK 10 (sicak onbellek) suresi: 757.031208ms

SONUC: T5 GECTI (< 2 sn, 1.000.000 kayit)
```
## İş bölümü

**Gamze İslam**
- Shard yerleşim sisteminin etkinleştirilmesi ve çalışır hâle getirilmesi (`YERLESIM=shard`).
- Shard yerleşimi, kopyalama ve katalog kapatma işlemlerindeki düzenlemeler.
- M1, M2 ve M3 ölçümlerinin gerçekleştirilmesi.
- M1, M2 ve M3 ölçüm sonuçlarının README'ye eklenmesi.
- T2/T3 çökme testi betiğinin eklenmesi ve macOS uyumluluğunun sağlanması.
- T1–T5 test sonuçlarının README'ye aktarılması ve belgelenmesi.
- README düzenlemeleri, içeriklerin birleştirilmesi ve son güncellemelerin yapılması.

**İlayda Aran**
- DiskDepo'nun mmap tabanlı geliştirmelerinin tamamlanması.
- DiskDepo testlerinin gerçekleştirilmesi.
- M5 bonus ölçümlerinin yapılması ve sonuçlarının belgelenmesi.
- Ölçüm ve test sonuçlarının README'ye aktarılmasına katkı.
- README birleştirme ve güncelleme çalışmalarına katkı.

**Fatma Hallı**
- DiskDepo'nun ilk geliştirmesinin yapılması.
- T1 STATS dağılım analizinin ve hesaplamalarının gerçekleştirilmesi.
- M4 bonus ölçümlerinin yapılması; işlemci bilgisi, komut ve sonuçların belgelenmesi.
- T1–T5 testlerinin gerçekleştirilmesi ve sonuçlarının elde edilmesi.
- Test sonuçlarının ve teknik bulguların paylaşılması.