# Dağıtık Vektör Deposu

Sistem Programlama 2026–2027 dönem ödevi kapsamında geliştirilen dağıtık vektör deposu uygulamasıdır.

Sistem; bir koordinatör ve birden fazla depolama düğümünden oluşur. Kayıtlar shard yerleşimi kullanılarak düğümlere dağıtılır ve belirlenen kopya sayısına göre çoğaltılır. Metin ve vektör verileri disk üzerinde ayrı dosyalarda saklanır. Vektör verilerine erişimde `mmap` kullanılır.

Bu README; sistemin mimarisini, kurulum ve çalıştırma adımlarını, ölçüm sonuçlarını, testleri ve grup içindeki iş bölümünü açıklar.

### Ödev belgeleri

- [Ödev metni](odev/ODEV-METNI.md)
- [Ödevin akışı](odev/ODEV-AKISI.md)
- [Uygulama örnekleri](uygulama/README.md)

## Repo nasıl kullanılmalıdır?

- Repo, grubun yalnızca bir üyesi tarafından fork'lanmalıdır. Diğer üyeler bu fork'a collaborator olarak eklenmelidir.
- Bütün grup aynı fork üzerinde çalışmalıdır.
- Tamamlanan proje fork'un `main` dalına gönderilmelidir.
- Şablon repoya (`Omu-Ceng-Research/vektor-deposu`) pull request açılmamalıdır.
- Teslim, fork'un `main` dalına gönderilen `v1.0` etiketiyle yapılmaktadır.

```bash
git clone https://github.com/<fork-sahibi>/vektor-deposu
cd vektor-deposu
git push origin main
git tag v1.0
git push origin v1.0
```

## İçindekiler

| Bileşen | Dosya | Açıklama |
|---|---|---|
| Küme üyeliği | `koordinator/kume.go`, `dugum/uyelik.go` | Katılım, kalp atışı ve düğüm durumu |
| gRPC arayüzü | `proto/kume.proto`, `kumepb/` | Düğümler arası iletişim |
| İstemci protokolü | `koordinator/protokol.go`, `koordinator/sunucu.go` | ADD, GET, ASK, ANSWER, STATS, QUIT |
| Embedding modeli | `koordinator/embedder.go` | Metinlerin vektöre dönüştürülmesi |
| Dil modeli | `koordinator/uretici.go` | Cevap üretimi |
| Disk depolama | `dugum/disk.go` | Kalıcı metin ve vektör depolama |
| Shard yerleşimi | `koordinator/yerlesim.go` | Kayıtların düğümlere dağıtılması |
| Çökme testleri | `scripts/cokme-testi.sh` | T2 ve T3 testleri |
| Ölçüm araçları | `cmd/yuk`, `cmd/onbellek`, `scripts/strace-dugum.sh` | Performans ve sistem çağrısı ölçümleri |

## 1. Gereksinimler

- Docker Desktop (Windows/macOS) veya Docker Engine (Linux)
- Go geliştirme ortamı
- `go-baslangic` reposundaki çalışma ortamı
- Docker Desktop üzerinde en az 4 GB bellek ayrılması

İmajlar ilk çalıştırmada indirilir.

## 2. Sistemi çalıştırma

Repo klasöründe:

```bash
docker compose up --build
```

Bu komut koordinatörü, depolama düğümlerini ve dil modeli bileşenlerini başlatır.

Arka planda çalıştırmak ve günlükleri izlemek için:

```bash
docker compose up --build -d
docker compose logs -f koordinator
docker compose logs -f dugum
```

Kümeyi durdurmak için:

```bash
docker compose down
```

Verileri de silerek durdurmak için:

```bash
docker compose down -v
```

## 3. Masal yükleme ve soru sorma

Gruba verilen `grup-NN.txt` dosyası `veri/` klasörüne kopyalanır.

Masalı yüklemek için:

```bash
docker compose exec koordinator bash /kod/scripts/yukle.sh /kod/veri/grup-NN.txt
```

Soru sormak için:

```bash
docker compose exec koordinator bash /kod/scripts/sor.sh "ASK 3 Kahramanın atının adı neydi?"
```

Cevap üretmek için:

```bash
docker compose exec koordinator bash /kod/scripts/sor.sh "ANSWER 5 Kahramanın atının adı neydi?"
```

Düğüm ve kayıt istatistiklerini görmek için:

```bash
docker compose exec koordinator bash /kod/scripts/sor.sh STATS
```

Örnek masal ve sorular:

- `veri/ornek-masal.txt`
- `veri/ornek-sorular.txt`

Örnek soruları topluca çalıştırmak için:

```bash
docker compose exec koordinator yuk soru-testi /kod/veri/ornek-sorular.txt
docker compose exec koordinator yuk soru-testi -answer /kod/veri/ornek-sorular.txt
```

Koordinatöre doğrudan bağlanmak için:

```bash
docker compose exec koordinator nc localhost 7000
```

Embedding işlemini kümeden bağımsız görmek için:

```bash
docker compose exec koordinator vektorle /kod/veri/ornek-masal.txt
docker compose exec koordinator vektorle -sor "Değerli eşyayı kim çaldı?" /kod/veri/ornek-masal.txt
```

## 4. Kümeyi yönetme

| Amaç | Komut |
|---|---|
| Düğüm sayısını 8 yapmak | `docker compose up -d --scale dugum=8` |
| 3. düğümü öldürmek | `docker kill -s KILL vektor-deposu-dugum-3` |
| 3. düğümü başlatmak | `docker start vektor-deposu-dugum-3` |
| Koordinatörü öldürmek | `docker kill -s KILL vektor-deposu-koordinator-1` |
| Embedder'ı öldürmek | `docker compose exec koordinator pkill -9 -f model-embedder` |
| Kümeyi durdurmak | `docker compose down` |
| Verileri de silmek | `docker compose down -v` |

### 4.1. Ölçüm araçları

Ölçümlerde gerçek embedding modelinin işlem süresini azaltmak için `.env` dosyasında `EMBEDDER=sahte-embedder` kullanılabilir.

| Amaç | Komut | Ölçüm |
|---|---|---|
| 10.000 ADD isteği göndermek | `docker compose exec koordinator yuk ekle -n 10000 -es 8` | M2 |
| 100 ASK isteği göndermek | `docker compose exec koordinator yuk sor -n 100 -k 10` | M1, M4 |
| Sistem çağrılarını izlemek | `bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1` | M3 |
| Önbellek durumunu görmek | `docker compose exec --index 1 dugum onbellek durum /veri/dugum-1/vektor.dat` | M1, M5 |
| Önbelleği boşaltmak | `docker compose exec --index 1 dugum onbellek bosalt /veri/dugum-1/vektor.dat` | M1, M5 |

`yuk ekle` komutunda `-tohum` ile aynı cümleler üretilebilir, `-ilk` ile başlangıç ID değeri belirlenebilir. Aynı ID ikinci kez gönderilirse `ERROR VAR` alınır.

`yuk` aracı yerel makineden de çalıştırılabilir:

```bash
go run ./cmd/yuk -adres 127.0.0.1:7000 sor -n 100
```

`onbellek bosalt`, verilen dosyanın sayfalarını önbellekten atmak için `posix_fadvise(POSIX_FADV_DONTNEED)` kullanır. İşlem sonrasında `onbellek durum` ile önbellek durumu kontrol edilebilir.

`strace-dugum.sh` çıktısı `strace-dugum-<no>.txt` dosyasına da yazılır.

## 5. Ayarlar

### 5.1. `.env`

| Değişken | Açıklama |
|---|---|
| `DUGUM_SAYISI` | Düğüm sayısı |
| `DEPO` | `bellek` veya `disk` |
| `EMBEDDER` | `model-embedder` veya `sahte-embedder` |

### 5.2. `kume.conf`

| Değişken | Açıklama |
|---|---|
| `KOPYA` | Her kaydın kaç düğümde saklanacağını belirler. |
| `YERLESIM` | `basit` veya `shard` yerleşim yöntemini seçer. |

Shard yerleşimini etkinleştirmek için:

```text
KOPYA=2
YERLESIM=shard
```

Ayar değiştirildikten sonra:

```bash
docker compose up --build -d
```

## 6. Geliştirme

Kod değişikliklerinden sonra:

```bash
docker compose up --build -d
```

Docker Compose olmadan yerel küme başlatmak için:

```bash
bash scripts/yerel-kume.sh 3 disk
```

Düğüm sonlandırma örneği:

```bash
kill -9 $(cat veri/log/dugum-2.pid)
```

Durdurmak için:

```bash
bash scripts/yerel-kume.sh durdur
```

## 7. Çok makineli çalışma

Sistem aynı ağ üzerinde bulunan en az iki makinede çalıştırılabilir.

| Makine | Çalışan | Script |
|---|---|---|
| Dil modeli makinesi | llama.cpp sunucusu | `scripts/dil-modeli.sh` |
| Küme makineleri | Koordinatör ve depolama düğümleri | `scripts/kume-makinesi.sh` |

Bütün makineler aynı ağda olmalı ve gerekli portlara erişim izni bulunmalıdır.

### 7.1. Dil modeli makinesi

Modeli başlatmak için:

```bash
bash scripts/dil-modeli.sh kucuk
```

Diğer seçenekler:

```bash
bash scripts/dil-modeli.sh orta
bash scripts/dil-modeli.sh buyuk --gpu
```

Model sunucusunu denemek ve günlükleri izlemek için:

```bash
bash scripts/dil-modeli.sh dene
docker logs -f vektor-dil-modeli
```

Durdurmak için:

```bash
bash scripts/dil-modeli.sh durdur
```

### 7.2. Küme makineleri

Koordinatör makinesinde:

```bash
bash scripts/kume-makinesi.sh koordinator 10.0.0.7
```

Depolama düğümleri ayrı terminallerde başlatılır. Örneğin koordinatörün IP adresi `10.0.0.5` ise:

```bash
bash scripts/kume-makinesi.sh dugum 10.0.0.5 1
```

Başka bir terminalde:

```bash
bash scripts/kume-makinesi.sh dugum 10.0.0.5 2
```

Düğüm kimliği, makinenin IP adresi ve düğüm numarası kullanılarak oluşturulur. Aynı komut tekrar çalıştırıldığında düğüm aynı kimlikle ve veri klasörüyle kümeye katılır.

IP adresi otomatik bulunamazsa:

```bash
IP=10.0.0.12 bash scripts/kume-makinesi.sh dugum 10.0.0.5 1
```

Tek başına geliştirme sırasında dil modeli makinesi kullanılamıyorsa:

```bash
bash scripts/kume-makinesi.sh koordinator yok
```

Bu durumda ANSWER dışındaki komutlar çalıştırılabilir.

## 8. gRPC kodunun yeniden üretilmesi

`proto/kume.proto` dosyası değiştirilirse `kumepb/` yeniden üretilmelidir.

Gerekli araçların kurulu olduğu ortamda:

```bash
protoc --go_out=. --go_opt=module=vektordeposu --go-grpc_out=. --go-grpc_opt=module=vektordeposu proto/kume.proto
```

## 9. Mimari ve tasarım kararları

### 9.1. Shard yerleşimi

Kayıtların depolama düğümlerine dağıtılması için shard yerleşim yöntemi kullanılır.

Yerleşim algoritmasında kayıt kimliği FNV-1a 64-bit hash fonksiyonundan geçirilir. Canlı düğümler kimliklerine göre sıralanır. Hash değeri kullanılarak başlangıç düğümü belirlenir ve kopyalar sıralı düğüm listesi üzerinde ilerlenerek seçilir.

Kopya sayısı `KOPYA` ayarıyla belirlenir. Örneğin `KOPYA=2` olduğunda her kayıt iki farklı düğüme yazılmaya çalışılır.

Yazma istekleri seçilen düğümlere paralel gönderilir. Gerekli kopya sayısına ulaşılamazsa işlem başarılı kabul edilmez. Başarılı yazma işlemlerinin ardından yerleşim bilgisi kataloğa kaydedilir.

### 9.2. Katalog yapısı

Koordinatör, kayıtların içeriklerini değil, kayıt kimliklerini ve bu kayıtların hangi düğümlerde tutulduğunu saklar.

`katalog.log` dosyasındaki her kayıt bir satır olarak tutulur:

```text
kayit_id dugum_id_1 dugum_id_2
```

Örnek:

```text
1000001 dugum-1 dugum-3
```

Yeni kayıtların yerleşim bilgileri dosyanın sonuna eklenir. Yazma işleminden sonra `fsync` çağrısıyla katalog bilgilerinin kalıcı depolamaya aktarılması sağlanır.

Koordinatör başlatıldığında katalog dosyası okunur ve yerleşim bilgileri yeniden belleğe yüklenir. Böylece koordinatörün yeniden başlatılması sırasında kayıtların depolama düğümlerinden yeniden oluşturulması gerekmez.

### 9.3. DiskDepo dosya biçimi

DiskDepo, metin ve vektör verilerini ayrı dosyalarda saklar.

**`metin.dat`**

Her metin kaydı aşağıdaki alanlardan oluşur:

- Kayıt kimliği: `uint64`
- Metin uzunluğu: `uint32`
- CRC32: `uint32`
- Metin içeriği

**`vektor.dat`**

Her vektör kaydı aşağıdaki alanlardan oluşur:

- Kayıt kimliği: `uint64`
- 384 adet `float32` değer

Bir vektör kaydının toplam boyutu 1544 bayttır.

Yazma işleminde metin verisi yazılıp `fsync` yapılır. Ardından vektör verisi yazılıp `fsync` yapılır.

### 9.4. DiskDepo açılış ve kurtarma işlemleri

DiskDepo başlatılırken dosyalar taranır ve kayıt yapıları kontrol edilir.

`metin.dat` dosyasında kayıt uzunlukları ve CRC32 değerleri doğrulanır. Geçersiz veya tamamlanmamış son kayıt bölümü temizlenir.

`vektor.dat` dosyasının boyutu kayıt boyutunun katlarına göre kontrol edilir. Tam olmayan son kayıt bölümü temizlenir. Vektör kayıtlarının kimlikleri metin kayıtlarıyla karşılaştırılır. Karşılığı bulunmayan vektör kayıtları temizlenir ve dosya yeniden düzenlenir.

Kontrollerden sonra vektör dosyası `mmap` ile belleğe eşlenir.

Yeni kayıt eklendiğinde dosyanın boyutu değişebileceği için güncel boyuta uygun yeni bir eşleme oluşturulur. Eski eşleme `Munmap` ile kaldırılır.

`Ara` işlemi okuma kilidi (`RLock`), `Kaydet` işlemi yazma kilidi (`Lock`) kullanır. Böylece eşleme yenilenirken eşzamanlı okuma işlemlerinin eski eşlemeye erişmesi engellenir.

## 10. Performans ölçümleri

### M1 — ASK performansı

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

### M1 ek ölçümü — 1.000.000 vektörde read ve mmap karşılaştırması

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

Bu ölçümde read yöntemi ortalama 2,2190 saniye, mmap yöntemi ise 4,2994 saniye sürmüştür. Read yöntemi yaklaşık 1,94 kat daha hızlı sonuç vermiştir.

mmap ölçümünde yaklaşık 94.239 major page fault görülmüştür. Bu sonuç, mmap yönteminin her koşulda read yönteminden daha hızlı olmayabileceğini göstermektedir.

Ölçüm macOS ortamında yapılmıştır. Linux/WSL2 ortamında soğuk önbellek karşılaştırması yapılmadığından sonuçlar farklı işletim sistemi ve önbellek koşullarına doğrudan genellenmemelidir.

### M2 — 10.000 ADD performansı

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

### M2 ek ölçümü — fsync ve fsync'siz yazma karşılaştırması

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

Bunun temel nedeni `fsync` çağrısının yazılan verilerin kalıcı depolamaya aktarılmasını beklemesidir. Fsync kullanılmadığında veriler işletim sistemi önbelleğinde kalabilir ve sistem çökmesi veya güç kesintisi durumunda kaybolabilir.

Bu nedenle fsync'siz sürüm yalnızca performans karşılaştırması amacıyla kullanılmıştır. Üretim kodunda veri kalıcılığını sağlamak için fsync korunmalıdır.

### M3 — Sistem çağrıları ölçümü

**Test yöntemi:**

Bir düğüm üzerinde 1.000 ADD ve ardından 100 ASK işlemi gerçekleştirilmiştir. İşlemler `strace -c -f` ile izlenmiş ve ölçüm üç kez tekrarlanmıştır.

**Komut:**

```bash
bash scripts/strace-dugum.sh 1 sh -c '/usr/local/bin/yuk ekle -n 1000 -es 1 -ilk 40000000000 && /usr/local/bin/yuk sor -n 100 -k 10'
```

Tekrarlarda başlangıç ID değerleri sırasıyla `40000000000`, `40000001000` ve `40000002000` olarak değiştirilmiştir.

**Tekrar sonuçları:**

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

**Sistem çağrısı dağılımı:**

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

**Değerlendirme:**

Ölçümlerde en fazla kullanılan sistem çağrısı futex olmuştur. Go çalışma zamanında goroutine'lerin eşzamanlanması ve bekletilmesi için kullanılır.

`nanosleep` çağrıları bekleme ve zamanlama işlemlerinde, `epoll_pwait` çağrıları G/Ç olaylarının beklenmesinde kullanılır.

`read` ve `write` veri okuma ve yazma işlemlerini, `fsync` yazılan verilerin kalıcı depolamaya aktarılmasını, `pwrite64` ise dosyanın belirli bir konumuna yazma işlemini gerçekleştirir.

`fstat` dosya bilgilerini sorgularken `mmap` ve `munmap` bellek eşlemelerini oluşturma ve kaldırma işlemlerinde kullanılır. `sched_yield` ise işlemcinin başka bir iş parçacığına zaman tanımasına yardımcı olur.

Futex çağrısının diğer çağrılara göre yüksek olması, Go çalışma zamanının eşzamanlama mekanizmasının ölçümde önemli bir yer tuttuğunu göstermektedir.

**Ölçüm notu:** Bu testte `strace -c -f` kullanılmış ve ADD ile ASK işlemleri aynı izleme oturumunda gerçekleştirilmiştir. Sonuçlar tek düğüm üzerindeki bu test çalışmasının sistem çağrılarını göstermektedir.

### M4 — Düğüm sayısına göre ASK 10 süresi (Bonus)

**Test ortamı:**

- İşletim sistemi: macOS
- Çalışma ortamı: Docker Desktop
- İşlemci: Apple M3
- Disk: SSD
- Depo: `DEPO=disk`
- Embedder: `EMBEDDER=sahte-embedder`
- Kayıt sayısı: 330 benzersiz kayıt

Düğüm sayısı 5, 3 ve 1 olacak şekilde ayarlanmış, ASK 10 sorgusu TCP üzerinden 3 kez ölçülmüştür.

**Ölçüm komutu:**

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

**Sonuçlar:**

| Düğüm sayısı | Tekrar 1 | Tekrar 2 | Tekrar 3 | Ortalama | Isınma hariç ortalama |
|---|---:|---:|---:|---:|---:|
| 1 düğüm | 8,34 ms | 6,62 ms | 5,79 ms | 6,92 ms | 6,21 ms |
| 3 düğüm | 10,97 ms | 6,40 ms | 6,96 ms | 8,11 ms | 6,68 ms |
| 5 düğüm | 25,35 ms | 6,79 ms | 7,32 ms | 13,15 ms | 7,06 ms |

**Değerlendirme:**

Veri seti küçük olduğu için arama süresinden çok ağ/gRPC gidiş-dönüşü ve koordinatörün sonuçları birleştirme maliyeti etkili olmuştur.

İlk isteğin ısınma etkisi hariç tutulduğunda düğüm sayısı 1'den 5'e çıkarken ortalama süre yaklaşık 0,85 ms artmıştır. Bu ölçümde paralel scatter-gather yaklaşımının sonuçları gözlemlenmiştir.

### M5 — Disk yazma ve mmap karşılaştırmaları (Bonus)

#### 1. Disk yazma karşılaştırmaları

10.000 kayıtla yapılan ölçümlerde her yöntem üç kez çalıştırılmış ve ortalama süre hesaplanmıştır.

**Deney ortamı:**

- İşletim sistemi: Linux WSL2, x86_64
- İşlemci: Intel Pentium Silver N5000 @ 1.10 GHz
- İşlemci sayısı: 4
- Disk: WSL2 sanal diskleri
- Çalıştırma: WSL2 terminali, Docker kullanılmadan

**write ve writev:**

| Yöntem | 1. ölçüm | 2. ölçüm | 3. ölçüm | Ortalama |
|---|---:|---:|---:|---:|
| İki write + fsync | 0,507 | 0,326 | 0,172 | 0,335 sn |
| writev + fsync | 0,175 | 0,223 | 0,367 | 0,255 sn |

**fsync ve fdatasync:**

| Yöntem | 1. ölçüm | 2. ölçüm | 3. ölçüm | Ortalama |
|---|---:|---:|---:|---:|
| İki write + fsync | 0,507 | 0,326 | 0,172 | 0,335 sn |
| İki write + fdatasync | 0,165 | 0,707 | 0,164 | 0,345 sn |

**fallocate karşılaştırması:**

| Yöntem | 1. ölçüm | 2. ölçüm | 3. ölçüm | Ortalama |
|---|---:|---:|---:|---:|
| İki write + fsync + fallocate | 0,676 | 0,550 | 0,181 | 0,469 sn |
| writev + fsync + fallocate | 0,103 | 0,138 | 0,162 | 0,134 sn |

`fallocate` işlemi süre ölçümünden önce yapıldığı için tabloda bu işlemin süresi bulunmamaktadır. `fdatasync + fallocate` kombinasyonu ölçülmemiştir.

**Değerlendirme:**

`writev`, fallocate kullanılmayan ölçümde daha düşük ortalama süre vermiştir. `fdatasync`, bu deneyde `fsync`'ten daha hızlı çıkmamıştır. `fallocate` sonuçları kullanılan yazma yöntemine göre değişmiştir.

Tekrarlar arasındaki süre farklılıkları nedeniyle kesin bir performans üstünlüğü çıkarılamaz. WSL2 sanallaştırması, önbellek ve sistem yükü sonuçları etkilemiş olabilir.

#### 2. mmap arama ve madvise karşılaştırmaları

200.000 vektör içeren yaklaşık 309 MB boyutundaki `/tmp/v.dat` dosyası kullanılmıştır. Her yöntem üç kez çalıştırılmış ve sürelerin aritmetik ortalaması alınmıştır.

**Komut örnekleri:**

```bash
./ara-m5 mmap /tmp/v.dat
./ara-m5 mmap /tmp/v.dat seq
./ara-m5 mmap /tmp/v.dat willneed
./ara-m5 mmap /tmp/v.dat soguk
./ara-m5 mmap /tmp/v.dat soguk seq
./ara-m5 mmap /tmp/v.dat soguk willneed
```

**Sonuçlar:**

| Yöntem | Önbellek | 1. ölçüm | 2. ölçüm | 3. ölçüm | Ortalama |
|---|---|---:|---:|---:|---:|
| Normal mmap | Sıcak | 1,381 | 0,810 | 0,758 | 0,983 sn |
| MADV_SEQUENTIAL | Sıcak | 0,771 | 0,752 | 0,667 | 0,730 sn |
| MADV_WILLNEED | Sıcak | 5,851 | 0,816 | 2,358 | 3,008 sn |
| Normal mmap | Soğuk | 1,085 | 0,760 | 0,786 | 0,877 sn |
| MADV_SEQUENTIAL | Soğuk | 3,694 | 0,668 | 0,743 | 1,702 sn |
| MADV_WILLNEED | Soğuk | 0,778 | 0,937 | 0,916 | 0,877 sn |

Süreler saniye cinsindendir.

**Değerlendirme:**

- Sıcak önbellekte MADV_SEQUENTIAL ortalama arama süresini normal mmap ölçümüne göre yaklaşık %25,7 azaltmıştır.
- Soğuk önbellekte MADV_SEQUENTIAL sonuçları değişkenlik göstermiştir.
- MADV_WILLNEED sıcak önbellekte daha iyi sonuç vermemiştir.
- Soğuk önbellekte MADV_WILLNEED ile normal mmap aynı ortalama süreyi vermiştir.
- Ölçümlerde major page fault sayısı 0 olarak raporlanmıştır.
- madvise seçenekleri performansı her koşulda artırmamaktadır.

**Test ortamı:**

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

## 11. Test sonuçları

### T1 — Shard dağılımı (R=2, 5 düğüm, 10.000 ADD)

Testte 10.000 özgün kayıt eklenmiş ve her kayıt iki düğümde saklanmıştır.

**STATS çıktısı:**

```text
DUGUM 1 172.18.0.3:7100 CANLI 4019
DUGUM 2 172.18.0.5:7100 CANLI 4023
DUGUM 3 172.18.0.6:7100 CANLI 3983
DUGUM 4 172.18.0.7:7100 CANLI 3981
DUGUM 5 172.18.0.8:7100 CANLI 3994
TOPLAM 10000
```

**Dağılım hesabı:**

- Toplam özgün kayıt: 10.000
- Toplam kopya: 20.000
- Beklenen ortalama düğüm başına kayıt: 20.000 / 5 = 4.000

| Düğüm | Kayıt sayısı | Sapma |
|---|---:|---:|
| Düğüm 1 | 4019 | +%0,48 |
| Düğüm 2 | 4023 | +%0,58 |
| Düğüm 3 | 3983 | -%0,43 |
| Düğüm 4 | 3981 | -%0,48 |
| Düğüm 5 | 3994 | -%0,15 |

En büyük sapma Düğüm 2'de %0,58 olarak ölçülmüştür.

**Sonuç:** Kayıt dağılımı dengelidir ve ölçümde en büyük sapma %0,58 olmuştur.

### T2 — Bir depolama düğümünün çökmesi

Test `scripts/cokme-testi.sh` betiğiyle gerçekleştirilmiştir.

Test sırasında bir depolama düğümü `kill -9` ile sonlandırılmıştır. Düğümün kaybından sonra 100 GET ve 5 ASK isteği gerçekleştirilmiştir.

**Kontrol edilenler:**

- GET isteklerinin hata veya boş yanıt döndürmemesi.
- ASK isteklerinin hata veya boş yanıt döndürmemesi.
- Çökme sonrasında başarılı yanıt alınabilmesi.

### T3 — Yük altında düğüm çökmesi ve yeniden başlatma

Test sırasında eşzamanlı ADD işlemleri yürütülürken bir depolama düğümü sonlandırılmış ve yeniden başlatılmıştır.

**Kontrol edilenler:**

- Başarılı ADD yanıtı alınan kayıtların kimliklerinin kaydedilmesi.
- Düğüm yeniden başlatıldıktan sonra bu kayıtların GET ile okunabilmesi.
- Başarılı ekleme yanıtı alınan kayıtlar arasında okunamayan kayıt bulunmaması.

**Test çıktısı:**

```text
$ ./scripts/cokme-testi.sh

==> T2 testi basliyor...
T2 (1 dugum kill -9, 100 GET + 5 ASK): GECTI

==> T3 testi basliyor...
T3 (yuk altinda kill -9 ve yeniden baslatma): GECTI
```

**Sonuç:** Betik tarafından gerçekleştirilen T2 ve T3 kontrolleri başarılı olmuştur.

### T4 — 5.000 ADD sonrası koordinatörün çökmesi ve yeniden başlatılması

**Geçme koşulu:** Önceden eklenen kayıtların GET ile okunabilmesi ve yeni ADD işlemlerinin devam edebilmesi.

**Koordinatör çökme ve yeniden başlatma çıktısı:**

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

**Sonuç:** Koordinatör yeniden başlatıldıktan sonra katalog bilgileri yüklenmiş, eski kayıtlar okunmuş ve yeni kayıt ekleme işlemi gerçekleştirilmiştir.

### T5 — Tek düğümde 1.000.000 vektör (~1,5 GB)

**Geçme koşulu:** Sıcak önbellekte ASK 10 işleminin 2 saniyenin altında tamamlanması.

**Test komutu:**

```bash
go run ./cmd/t5
```

**Test çıktısı:**

```text
DiskDepo aciliyor...
DiskDepo acildi (3.562s). Kayit sayisi: 1000000

Donen sonuc: 10

ASK 10 (sicak onbellek) suresi: 757.031208ms

SONUC: T5 GECTI (< 2 sn, 1.000.000 kayit)
```

**Sonuç:** DiskDepo bir milyon kaydı açmış ve sıcak önbellekte ASK 10 sorgusunu 2 saniyenin altında tamamlamıştır.

## 12. İş bölümü

### Gamze İslam

- Shard yerleşim sisteminin etkinleştirilmesi ve çalışır hâle getirilmesi (`YERLESIM=shard`).
- Shard yerleşimi, kopyalama ve katalog kapatma işlemlerindeki düzenlemeler.
- M1, M2 ve M3 ölçümlerinin gerçekleştirilmesi.
- M1, M2 ve M3 ölçüm sonuçlarının README'ye eklenmesi.
- T2/T3 çökme testi betiğinin eklenmesi ve macOS uyumluluğunun sağlanması.
- T1–T5 test sonuçlarının README'ye aktarılması ve belgelenmesi.
- README düzenlemeleri, içeriklerin birleştirilmesi ve son güncellemelerin yapılması.

### İlayda Aran

- DiskDepo'nun mmap tabanlı geliştirmelerinin tamamlanması.
- DiskDepo testlerinin gerçekleştirilmesi.
- M5 bonus ölçümlerinin yapılması ve sonuçlarının belgelenmesi.
- Ölçüm ve test sonuçlarının README'ye aktarılmasına katkı.
- README birleştirme ve güncelleme çalışmalarına katkı.

### Fatma Hallı

- DiskDepo'nun ilk geliştirmesinin yapılması.
- T1 STATS dağılım analizinin ve hesaplamalarının gerçekleştirilmesi.
- M4 bonus ölçümlerinin yapılması; işlemci bilgisi, komut ve sonuçların belgelenmesi.
- T1–T5 testlerinin gerçekleştirilmesi ve sonuçlarının elde edilmesi.
- Test sonuçlarının ve teknik bulguların paylaşılması.
