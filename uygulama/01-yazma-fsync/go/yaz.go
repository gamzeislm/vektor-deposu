//go:build linux

package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

func writev(fd int, parcalar ...[]byte) (int, error) {
	iov := make([]syscall.Iovec, len(parcalar))
	toplam := 0

	for i, p := range parcalar {
		iov[i].Base = &p[0]
		iov[i].SetLen(len(p))
		toplam += len(p)
	}

	n, _, e := syscall.Syscall(
		syscall.SYS_WRITEV,
		uintptr(fd),
		uintptr(unsafe.Pointer(&iov[0])),
		uintptr(len(iov)),
	)
	if e != 0 {
		return int(n), e
	}
	if int(n) != toplam {
		return int(n), syscall.EIO
	}
	return int(n), nil
}

func writeAll(f *os.File, data []byte) error {
	for len(data) > 0 {
		n, err := f.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return syscall.EIO
		}
		data = data[n:]
	}
	return nil
}

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "kullanim: yaz <dosya> <adet> <yok|fsync|fdatasync> [writev] [fallocate]")
		os.Exit(2)
	}

	adet, err := strconv.Atoi(os.Args[2])
	if err != nil || adet <= 0 {
		panic("adet pozitif bir sayi olmali")
	}

	mod := os.Args[3]
	if mod != "yok" && mod != "fsync" && mod != "fdatasync" {
		panic("gecersiz senkronizasyon modu")
	}

	vektorlu := len(os.Args) > 4 && os.Args[4] == "writev"
	fallocate := len(os.Args) > 5 && os.Args[5] == "fallocate"

	f, err := os.OpenFile(os.Args[1], os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	bilgi, err := f.Stat()
	if err != nil {
		panic(err)
	}
	if bilgi.Size() != 0 {
		panic("test dosyasi bos olmali; yeni bir dosya adi kullanin")
	}

	fd := int(f.Fd())

	if fallocate {
		var toplam int64
		for i := 0; i < adet; i++ {
			metin := fmt.Sprintf("Kayıt %d: masaldaki bir cümle.", i)
			toplam += int64(16 + len([]byte(metin)))
		}

		err = unix.Fallocate(fd, unix.FALLOC_FL_KEEP_SIZE, 0, toplam)
		if err != nil {
			panic(err)
		}
	}

	basla := time.Now()

	for i := 0; i < adet; i++ {
		metin := []byte(fmt.Sprintf("Kayıt %d: masaldaki bir cümle.", i))

		baslik := make([]byte, 16)
		binary.LittleEndian.PutUint64(baslik[0:], uint64(i))
		binary.LittleEndian.PutUint32(baslik[8:], uint32(len(metin)))
		binary.LittleEndian.PutUint32(baslik[12:], crc32.ChecksumIEEE(metin))

		if vektorlu {
			_, err = writev(fd, baslik, metin)
		} else {
			err = writeAll(f, baslik)
			if err == nil {
				err = writeAll(f, metin)
			}
		}
		if err != nil {
			panic(err)
		}

		switch mod {
		case "fsync":
			err = f.Sync()
		case "fdatasync":
			err = syscall.Fdatasync(fd)
		}
		if err != nil {
			panic(err)
		}
	}

	sure := time.Since(basla).Seconds()

	yazma := "iki-write"
	if vektorlu {
		yazma = "writev"
	}

	fmt.Printf(
		"%d kayit, yazma=%s, mod=%s, fallocate=%t: %.3f sn, %.0f kayit/sn\n",
		adet, yazma, mod, fallocate, sure, float64(adet)/sure,
	)
}
