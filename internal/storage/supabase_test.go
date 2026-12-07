package supabase

import (
	"bytes"
	"errors"
	"testing"
)

func TestValidateAndReadUpload(t *testing.T) {
	validJPEG := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}
	validPNG := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 0x00, 0x00, 0x00, 0x0D, 'I', 'H', 'D', 'R'}
	validWebP := []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")
	validPDF := []byte("%PDF-1.4\n%test-pdf-content\n")

	tests := []struct {
		name       string
		filename   string
		content    []byte
		maxBytes   int64
		allowed    map[string]string
		defaultExt string
		wantExt    string
		wantMIME   string
		wantErr    bool
	}{
		{
			name:     "valid JPEG image",
			filename: "avatar.JPG",
			content:  validJPEG,
			maxBytes: MaxImageUploadBytes,
			allowed:  allowedImageExtMIME,
			wantExt:  ".jpg",
			wantMIME: "image/jpeg",
		},
		{
			name:     "valid PNG image",
			filename: "org.png",
			content:  validPNG,
			maxBytes: MaxImageUploadBytes,
			allowed:  allowedImageExtMIME,
			wantExt:  ".png",
			wantMIME: "image/png",
		},
		{
			name:     "valid WebP image",
			filename: "photo.webp",
			content:  validWebP,
			maxBytes: MaxImageUploadBytes,
			allowed:  allowedImageExtMIME,
			wantExt:  ".webp",
			wantMIME: "image/webp",
		},
		{
			name:       "valid PDF warta with default extension",
			filename:   "warta-mingguan",
			content:    validPDF,
			maxBytes:   MaxWartaUploadBytes,
			allowed:    allowedWartaExtMIME,
			defaultExt: ".pdf",
			wantExt:    ".pdf",
			wantMIME:   "application/pdf",
		},
		{
			name:     "spoofed HTML disguised as jpg rejected",
			filename: "evil.jpg",
			content:  []byte("<html><script>alert(1)</script></html>"),
			maxBytes: MaxImageUploadBytes,
			allowed:  allowedImageExtMIME,
			wantErr:  true,
		},
		{
			name:     "spoofed plain text disguised as jpg rejected",
			filename: "notes.jpeg",
			content:  []byte("just some plain text"),
			maxBytes: MaxImageUploadBytes,
			allowed:  allowedImageExtMIME,
			wantErr:  true,
		},
		{
			name:     "spoofed PNG disguised as pdf rejected",
			filename: "fake.pdf",
			content:  validPNG,
			maxBytes: MaxWartaUploadBytes,
			allowed:  allowedWartaExtMIME,
			wantErr:  true,
		},
		{
			name:     "disallowed svg extension rejected",
			filename: "vector.svg",
			content:  []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>"),
			maxBytes: MaxImageUploadBytes,
			allowed:  allowedImageExtMIME,
			wantErr:  true,
		},
		{
			name:     "disallowed exe extension rejected",
			filename: "payload.exe",
			content:  []byte("MZ\x90\x00"),
			maxBytes: MaxWartaUploadBytes,
			allowed:  allowedWartaExtMIME,
			wantErr:  true,
		},
		{
			name:     "empty file rejected",
			filename: "empty.png",
			content:  nil,
			maxBytes: MaxImageUploadBytes,
			allowed:  allowedImageExtMIME,
			wantErr:  true,
		},
		{
			name:     "image exceeding MaxImageUploadBytes rejected",
			filename: "huge.png",
			content:  append(append([]byte{}, validPNG...), bytes.Repeat([]byte("A"), int(MaxImageUploadBytes))...),
			maxBytes: MaxImageUploadBytes,
			allowed:  allowedImageExtMIME,
			wantErr:  true,
		},
		{
			name:     "warta exceeding MaxWartaUploadBytes rejected",
			filename: "huge.pdf",
			content:  append(append([]byte{}, validPDF...), bytes.Repeat([]byte("A"), int(MaxWartaUploadBytes))...),
			maxBytes: MaxWartaUploadBytes,
			allowed:  allowedWartaExtMIME,
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, ext, mime, err := ValidateAndReadUpload(
				bytes.NewReader(tc.content),
				tc.filename,
				tc.maxBytes,
				tc.allowed,
				tc.defaultExt,
			)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, ErrInvalidUpload) {
					t.Fatalf("expected ErrInvalidUpload, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ext != tc.wantExt {
				t.Fatalf("ext = %q, want %q", ext, tc.wantExt)
			}
			if mime != tc.wantMIME {
				t.Fatalf("mime = %q, want %q", mime, tc.wantMIME)
			}
			if !bytes.Equal(data, tc.content) {
				t.Fatalf("read bytes mismatch: got %d bytes, want %d", len(data), len(tc.content))
			}
		})
	}
}
