package litellm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
)

// parseSSEStream reads an SSE response body and sends token content to the out channel.
// The channel is closed when the stream ends or ctx is cancelled.
func parseSSEStream(ctx context.Context, body io.ReadCloser, out chan<- string) {
	defer body.Close()
	defer close(out)

	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return
		default:
		}

		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			return
		}

		var delta streamDelta
		if err := json.NewDecoder(bytes.NewReader([]byte(data))).Decode(&delta); err != nil {
			continue
		}

		if len(delta.Choices) == 0 {
			continue
		}
		content := delta.Choices[0].Delta.Content
		if content != "" {
			select {
			case out <- content:
			case <-ctx.Done():
				return
			}
		}
	}
}
