package main

import (
	"bufio"
	"flag"
	"github.com/go-audio/wav"
	"github.com/hraban/opus"
	yaklog "github.com/yaklang/yaklang/common/log"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	input := flag.String("i", "", "被转码的文件")
	output := flag.String("o", "", "转码后的文件名")
	flag.Parse()
	if len(*input) == 0 {
		flag.Usage()
		os.Exit(1)
	}
	if len(*output) == 0 {
		ext := filepath.Ext(*input)
		if len(ext) > 0 {
			*output = strings.TrimSuffix(*input, ext)
		}
		*output += ".opus"
	}
	convert(*input, *output)
}

const (
	sampleRate = 16000  // 16kHz 采样率
	frameSize  = 640    // 40ms 对应的采样数 (16000Hz * 40ms)
	channels   = 1      // 单声道
	bitRate    = 256000 // Opus 比特率，可调整
)

func convert(input, output string) {
	fout, err := os.Open(input)
	if err != nil {
		yaklog.Fatal(err)
	}
	defer fout.Close()
	buf, err := wav.NewDecoder(fout).FullPCMBuffer()
	if err != nil {
		yaklog.Fatal(err)
	}
	pcm := toInt16(buf.Data)
	enc, err := opus.NewEncoder(sampleRate, channels, opus.AppAudio)
	if err != nil {
		yaklog.Fatal(err)
	}
	enc.SetBitrate(bitRate)
	f, err := os.Create(output)
	if err != nil {
		yaklog.Fatal(err)
	}
	defer f.Close()
	fin := bufio.NewWriter(f)
	defer fin.Flush()
	data := make([]byte, 4000)
	for i := 0; i+frameSize <= len(pcm); i += frameSize {
		n, err := enc.Encode(pcm[i:i+frameSize], data)
		if err != nil {
			log.Fatal(err)
		}
		fin.Write(data[:n])
	}
}

func toInt16(input []int) []int16 {
	output := make([]int16, len(input))
	for i, num := range input {
		output[i] = int16(num)
	}
	left, right := 0, len(output)-1
	for left <= right {
		mid := (left + right) / 2
		if output[mid] == 0 {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return output[:right+1]
}
