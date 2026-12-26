package logfile

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

func open(path string) (*os.File, os.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, fmt.Errorf("find log file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("log file %s is not a normal file", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open log file: %w", err)
	}
	info, err = file.Stat()
	if err != nil {
		return nil, nil, errors.Join(fmt.Errorf("measure log file: %w", err), file.Close())
	}
	return file, info, nil
}

func readLine(ctx context.Context, reader *bufio.Reader, line *[]byte) (length int64, isComplete bool, isTooLong bool, err error) {
	*line = (*line)[:0]
	for {
		part, err := reader.ReadSlice('\n')
		length += int64(len(part))
		if !isTooLong && len(*line)+len(part) > maxLineBytes {
			isTooLong = true
			*line = (*line)[:0]
		}
		if !isTooLong {
			*line = append(*line, part...)
		}
		switch {
		case err == nil:
			return length, true, isTooLong, nil
		case errors.Is(err, bufio.ErrBufferFull):
			if ctx.Err() != nil {
				return 0, false, false, nil
			}
		case errors.Is(err, io.EOF):
			return 0, false, false, nil
		default:
			return 0, false, false, fmt.Errorf("read log file: %w", err)
		}
	}
}

func isSameFile(file *os.File, size int64, position Position) (bool, error) {
	if position.Offset == 0 {
		return true, nil
	}
	if position.Offset < 0 || position.Offset > size || position.HeadLength <= 0 || position.HeadLength > min(position.Offset, maxHeadBytes) {
		return false, nil
	}
	hash, err := headHash(file, position.HeadLength)
	if err != nil || hash != position.HeadHash {
		return false, err
	}
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, position.Offset-1); err != nil {
		return false, fmt.Errorf("read log file: %w", err)
	}
	return last[0] == '\n', nil
}

func positionAt(file *os.File, info os.FileInfo, offset int64) (Position, error) {
	if offset == 0 {
		return Position{}, nil
	}
	headLength := min(offset, maxHeadBytes)
	hash, err := headHash(file, headLength)
	if err != nil {
		return Position{}, err
	}
	return Position{Offset: offset, HeadLength: headLength, HeadHash: hash, ModifiedAt: info.ModTime().UnixNano()}, nil
}

func headHash(file *os.File, length int64) (string, error) {
	head := make([]byte, length)
	if _, err := file.ReadAt(head, 0); err != nil {
		return "", fmt.Errorf("read start of log file: %w", err)
	}
	hash := sha256.Sum256(head)
	return hex.EncodeToString(hash[:]), nil
}

func lastLineEnd(file *os.File, size int64) (int64, error) {
	chunk := make([]byte, readBufferLen)
	for end := size; end > 0; {
		start := max(0, end-readBufferLen)
		part := chunk[:end-start]
		if _, err := file.ReadAt(part, start); err != nil {
			return 0, fmt.Errorf("read end of log file: %w", err)
		}
		if index := bytes.LastIndexByte(part, '\n'); index >= 0 {
			return start + int64(index) + 1, nil
		}
		end = start
	}
	return 0, nil
}
