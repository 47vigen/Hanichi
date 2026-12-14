package podcast

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
)

const (
	sampleRate = 24000
	pcmRate    = sampleRate * 2 // bytes per second of 16-bit mono PCM
)

// Normalize each segment before concatenation so timestamps are based on its
// decoded sample count, even when the provider changes rate or encoding.
func decodePCM(ctx context.Context, audio []byte) ([]byte, error) {
	format := audioFormat(audio)
	if format == "" {
		return nil, errors.New("unsupported speech audio format")
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-nostdin", "-protocol_whitelist", "pipe",
		"-f", format, "-i", "pipe:0", "-map", "0:a:0", "-ac", "1", "-ar", "24000",
		"-t", "90", "-f", "s16le", "pipe:1")
	cmd.Stdin = bytes.NewReader(audio)
	pcm, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	if len(pcm) == 0 || len(pcm) >= 90*pcmRate {
		return nil, errors.New("speech segment has invalid duration")
	}
	return pcm, nil
}

func encodeMP3(ctx context.Context, pcm io.Reader, output io.Writer) error {
	cmd := mp3Encoder(ctx, "pipe:0", "pipe:1")
	cmd.Stdin, cmd.Stdout = pcm, output
	return cmd.Run()
}

func mp3Encoder(ctx context.Context, input, destination string) *exec.Cmd {
	return exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-nostdin",
		"-protocol_whitelist", "file,concat,pipe", "-f", "s16le", "-ar", "24000", "-ac", "1", "-i", input,
		"-codec:a", "libmp3lame", "-b:a", "80k", "-f", "mp3", destination)
}
