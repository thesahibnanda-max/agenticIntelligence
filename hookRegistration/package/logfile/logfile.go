package logfile

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	maxHeadBytes  = 1 << 10
	maxLineBytes  = 8 << 20
	readBufferLen = 64 << 10
)

func End(path string) (Position, error) {
	file, info, err := open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Position{}, nil
	}
	if err != nil {
		return Position{}, err
	}
	defer file.Close()
	offset, err := lastLineEnd(file, info.Size())
	if err != nil {
		return Position{}, err
	}
	return positionAt(file, info, offset)
}

func HasMore(path string, position Position) bool {
	info, err := os.Stat(path)
	return err == nil && (info.Size() != position.Offset || (position.Offset > 0 && info.ModTime().UnixNano() != position.ModifiedAt))
}

func Read(ctx context.Context, params ReadParams) (ReadResult, error) {
	file, info, err := open(params.Path)
	if err != nil {
		return ReadResult{}, err
	}
	defer file.Close()
	size := info.Size()

	result := ReadResult{}
	offset := params.Position.Offset
	isSame, err := isSameFile(file, size, params.Position)
	if err != nil {
		return ReadResult{}, err
	}
	if !isSame {
		offset, result.WasReplaced = 0, true
	}
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return ReadResult{}, fmt.Errorf("move in log file: %w", err)
	}

	reader := bufio.NewReaderSize(io.LimitReader(file, size-offset), readBufferLen)
	line := []byte{}
	for {
		if ctx.Err() != nil {
			result.HasMore = true
			break
		}
		length, isComplete, isTooLong, err := readLine(ctx, reader, &line)
		if err != nil {
			return ReadResult{}, err
		}
		if !isComplete {
			break
		}
		offset += length
		if isTooLong {
			result.SkippedLines++
			continue
		}
		if !params.Handle(line) {
			result.HasMore = offset < size
			break
		}
	}

	result.Position, err = positionAt(file, info, offset)
	return result, err
}
