package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// d88 to 2d
// Ref: https://boukichi.github.io/HuDisk/DISK.html

func main() {
	d88, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	name2d := os.Args[1] + ".2d"
	f2d, err := os.Create(name2d)
	if err != nil {
		panic(err)
	}
	defer f2d.Close()

	pos := 0

	// Header
	// -------------------------------------------------------
	diskName := d88[pos : pos+17]
	pos += 17
	// reserved
	pos += 9
	writeProtect := d88[pos]
	pos += 1
	diskType := d88[pos]
	pos += 1
	diskSize := binary.LittleEndian.Uint32(d88[pos : pos+4])
	pos += 4

	fmt.Printf("Disk name: %d\n", len(diskName))
	fmt.Printf("Write protect: %02x\n", writeProtect)
	fmt.Printf("Disk type: %02x\n", diskType)
	fmt.Printf("Disk size: %d\n", diskSize)
	fmt.Println("")

	// Tracks
	// -------------------------------------------------------
	i := 0
	for ; i < 164; i++ {
		offset := binary.LittleEndian.Uint32(d88[pos : pos+4])
		pos += 4
		if offset == 0 {
			break
		}
		fmt.Printf("Track offsets[%3d]: %08x\n", i, offset)
		err := dumpTrack(f2d, d88, i, offset)
		if err != nil {
			panic(err)
		}
	}
	for ; i < 164; i++ {
		binary.LittleEndian.Uint32(d88[pos : pos+4])
		pos += 4
	}

	fmt.Println("")
	fmt.Printf("total: %d\n", len(d88))
}

func dumpTrack(w io.Writer, img []byte, i int, offset uint32) error {
	pos := int(offset)
	sectors := 0

	fmt.Printf("track %3d\n", i)

	for {
		// sector header
		c := img[pos]
		pos += 1
		h := img[pos]
		pos += 1
		r := img[pos]
		pos += 1
		n := img[pos]
		pos += 1
		s := binary.LittleEndian.Uint16(img[pos : pos+2])
		pos += 2
		d := img[pos]
		pos += 1
		delFlag := img[pos]
		pos += 1
		status := img[pos]
		pos += 1
		// reserved
		pos += 5
		sectorSize := binary.LittleEndian.Uint16(img[pos : pos+2])
		pos += 2

		fmt.Printf("  C:%2d,H:%d,R:%2d/%2d,N:%4d,    d:%02x,flag:%02x,status:%02x,size:%4d\n",
			c,
			h,
			r,
			s,
			128<<n,
			d,
			delFlag,
			status,
			sectorSize,
		)

		_, err := w.Write(img[pos : pos+int(sectorSize)])
		if err != nil {
			return fmt.Errorf("dump failed: %w", err)
		}
		pos += int(sectorSize)

		if sectors == 0 {
			sectors = int(s)
		}
		sectors -= 1
		if sectors == 0 {
			break
		}
	}

	fmt.Printf("  next: %08x(%d)\n", pos, pos)
	return nil
}
