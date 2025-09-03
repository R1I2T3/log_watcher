package watcher

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"strings"
	"time"
)

// It will read whole file and return last 10 logs it is not optimized for our use case.
func ReadLastNLines(path string, n int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		if len(lines) > n {
			lines = lines[1:]
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines[len(lines)-n:], nil
}

// it is optimized version of above code as it is reading only last mb of log instead of reading whole file
func ReadChunkLogs(path string, n int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close() // Defer will close the file after function is finished which help to manage resources
	stats, err := file.Stat()
	var (
		fileSize     = int(stats.Size())
		chunkSize    = 1024
		bytesArray   = make([]byte, 0)
		logs         = make([]string, 0)
		currentLines = 0
	)
	for offset := 0; offset < fileSize; {
		readSize := chunkSize
		if chunkSize > fileSize-offset {
			readSize = fileSize - offset
		}
		offset += readSize
		chunk := make([]byte, readSize)
		if _, err := file.Seek(int64(fileSize-offset), io.SeekStart); err != nil {
			return nil, err
		}
		if _, err := file.Read(chunk); err != nil {
			return nil, err
		}
		bytesArray = append(chunk, bytesArray...)
		currentLines += bytes.Count(chunk, []byte{'\n'})
		if currentLines >= n {
			break
		}
	}
	allLines := bytes.Split(bytesArray, []byte{'\n'})
	if len(allLines) > n {
		allLines = allLines[len(allLines)-n-1:]
	}
	for _, line := range allLines {
		if len(line) > 0 {
			logs = append(logs, string(line))
		}
	}
	return logs, nil
}

// This function polls the request from the client in every one second if it new line came then it will push it to log channel.
func TailLogs(path string, logChan chan string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	file.Seek(0, io.SeekEnd)
	reader := bufio.NewReader(file)
	for {
		log, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				time.Sleep(1 * time.Second)
				continue
			}
			return
		}
		logChan <- strings.TrimSpace(log)
	}
}
