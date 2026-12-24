// 03 — read ile mmap: vektor.dat üzerinde brute-force arama, getrusage ile page fault sayıları
//
// vektor.dat biçimi ödevdekiyle aynı: [id: uint64][384 × float32] = 1544 bayt
//
// Derleme:  gcc -O2 -Wall -o ara ara.c -lm
// Kullanım:
//   ./ara uret <dosya> <adet>                 # adet birim vektör üretir (200000 ≈ 300 MB)
//   ./ara read <dosya> [soguk]                # bütün dosyayı malloc + read ile okuyup arar
//   ./ara-m5 mmap <dosya> [soguk] [seq] [willneed]      # dosyayı mmap ile eşleyip arar
//     soguk : önce posix_fadvise(DONTNEED) ile dosyayı sayfa önbelleğinden atar (root gerekmez)
//     seq   : madvise(MADV_SEQUENTIAL) ipucu verir

#include <fcntl.h>
#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/resource.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

#define BOYUT 384
#define KAYIT (8 + BOYUT * 4)
#define K 5

static uint64_t durum = 88172645463325252ull;

static float rastgele(void) {
    durum ^= durum << 13;
    durum ^= durum >> 7;
    durum ^= durum << 17;
    return (float)((durum >> 11) *
           (1.0 / 9007199254740992.0)) - 0.5f;
}

static double simdi(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return t.tv_sec + t.tv_nsec / 1e9;
}

static void uret(const char *yol, long adet) {
    int fd = open(yol, O_WRONLY | O_CREAT | O_TRUNC, 0644);
    if (fd < 0) {
        perror("open");
        exit(1);
    }

    uint8_t *b = malloc(KAYIT * 1024L);
    if (!b) {
        perror("malloc");
        exit(1);
    }

    for (long i = 0; i < adet;) {
        long parti = 0;

        for (; parti < 1024 && i < adet; parti++, i++) {
            uint8_t *r = b + parti * KAYIT;
            uint64_t id = (uint64_t)i;
            float v[BOYUT], uz = 0;

            for (int j = 0; j < BOYUT; j++) {
                v[j] = rastgele();
                uz += v[j] * v[j];
            }

            uz = sqrtf(uz);

            for (int j = 0; j < BOYUT; j++)
                v[j] /= uz;

            memcpy(r, &id, 8);
            memcpy(r + 8, v, sizeof v);
        }

        if (write(fd, b, parti * KAYIT) != parti * KAYIT) {
            perror("write");
            exit(1);
        }
    }

    fdatasync(fd);
    close(fd);
    free(b);

    printf("%ld vektör yazıldı (%.0f MB).\n",
           adet, adet * (double)KAYIT / 1e6);
}

static void ara(const uint8_t *veri, long adet) {
    float sorgu[BOYUT];
    long hedef = adet > 12345 ? 12345 : adet / 2;

    memcpy(sorgu, veri + hedef * KAYIT + 8, sizeof sorgu);

    for (int j = 0; j < BOYUT; j++)
        sorgu[j] += rastgele() * 0.01f;

    uint64_t eniyi_id[K];
    float eniyi[K];

    for (int i = 0; i < K; i++) {
        eniyi[i] = -2;
        eniyi_id[i] = 0;
    }

    for (long i = 0; i < adet; i++) {
        const uint8_t *r = veri + i * KAYIT;
        float v[BOYUT], s = 0;

        memcpy(v, r + 8, sizeof v);

        for (int j = 0; j < BOYUT; j++)
            s += v[j] * sorgu[j];

        if (s > eniyi[K - 1]) {
            int p = K - 1;

            while (p > 0 && eniyi[p - 1] < s) {
                eniyi[p] = eniyi[p - 1];
                eniyi_id[p] = eniyi_id[p - 1];
                p--;
            }

            eniyi[p] = s;
            memcpy(&eniyi_id[p], r, 8);
        }
    }

    for (int i = 0; i < K; i++)
        printf("  %6llu  %.4f\n",
               (unsigned long long)eniyi_id[i], eniyi[i]);
}

int main(int argc, char **argv) {
    if (argc < 3) {
        fprintf(stderr,
                "kullanım: %s uret <dosya> <adet> | mmap <dosya> [soguk] [seq] [willneed]\n",
                argv[0]);
        return 2;
    }

    const char *komut = argv[1];
    const char *yol = argv[2];

    if (strcmp(komut, "uret") == 0) {
        uret(yol, argc > 3 ? atol(argv[3]) : 200000);
        return 0;
    }

    if (strcmp(komut, "mmap") != 0) {
        fprintf(stderr, "Bu deney yalnızca mmap komutunu destekler.\n");
        return 2;
    }

    int soguk = 0, seq = 0, willneed = 0;

    for (int i = 3; i < argc; i++) {
        if (strcmp(argv[i], "soguk") == 0) soguk = 1;
        if (strcmp(argv[i], "seq") == 0) seq = 1;
        if (strcmp(argv[i], "willneed") == 0) willneed = 1;
    }

    int fd = open(yol, O_RDONLY);
    if (fd < 0) {
        perror("open");
        return 1;
    }

    struct stat st;
    if (fstat(fd, &st) != 0) {
        perror("fstat");
        close(fd);
        return 1;
    }

    long adet = st.st_size / KAYIT;

    if (soguk)
        posix_fadvise(fd, 0, 0, POSIX_FADV_DONTNEED);

    struct rusage once, sonra;
    getrusage(RUSAGE_SELF, &once);

    double basla = simdi();

    uint8_t *m = mmap(NULL, st.st_size, PROT_READ, MAP_SHARED, fd, 0);

    if (m == MAP_FAILED) {
        perror("mmap");
        close(fd);
        return 1;
    }

    if (seq)
        madvise(m, st.st_size, MADV_SEQUENTIAL);

    if (willneed)
        madvise(m, st.st_size, MADV_WILLNEED);

    ara(m, adet);

    munmap(m, st.st_size);

    double sure = simdi() - basla;

    getrusage(RUSAGE_SELF, &sonra);

    printf("mmap%s%s%s: %ld vektör, %.3f sn, minor fault %ld, major fault %ld\n",
           soguk ? " soguk" : "",
           seq ? " seq" : "",
           willneed ? " willneed" : "",
           adet, sure,
           sonra.ru_minflt - once.ru_minflt,
           sonra.ru_majflt - once.ru_majflt);

    close(fd);
    return 0;
}
