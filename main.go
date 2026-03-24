package main

import (
	"bytes"
	"fmt"
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"github.com/saintfish/chardet"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/transform"
)

func main() {
	a := app.New()
	w := a.NewWindow("TXT Encoding Converter")
	w.Resize(fyne.NewSize(520, 380))

	var utf8Data []byte
	var detectedCharset string

	fileLabel := widget.NewLabel("No file loaded")
	fileLabel.Wrapping = fyne.TextWrapWord

	encodingLabel := widget.NewLabel("Detected encoding: -")
	encodingLabel.TextStyle = fyne.TextStyle{Bold: true}

	previewLabel := widget.NewLabel("")
	previewLabel.Wrapping = fyne.TextWrapWord

	saveBtn := widget.NewButton("Save as UTF-8...", nil)
	saveBtn.Disable()

	openBtn := widget.NewButton("Open TXT File...", func() {
		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if reader == nil {
				return
			}
			defer reader.Close()

			data, err := io.ReadAll(reader)
			if err != nil {
				dialog.ShowError(err, w)
				return
			}

			fileName := reader.URI().Name()
			fileLabel.SetText(fmt.Sprintf("File: %s (%d bytes)", fileName, len(data)))

			detector := chardet.NewTextDetector()
			result, err := detector.DetectBest(data)
			if err != nil {
				encodingLabel.SetText("Detected encoding: unknown")
				dialog.ShowError(fmt.Errorf("encoding detection failed: %w", err), w)
				return
			}

			detectedCharset = result.Charset
			encodingLabel.SetText(fmt.Sprintf("Detected encoding: %s (confidence: %d%%)", result.Charset, result.Confidence))

			converted, err := decodeToUTF8(data, detectedCharset)
			if err != nil {
				dialog.ShowError(fmt.Errorf("conversion failed: %w", err), w)
				return
			}
			utf8Data = converted

			preview := string(utf8Data)
			if len(preview) > 500 {
				preview = preview[:500] + "\n... (truncated)"
			}
			previewLabel.SetText(preview)

			saveBtn.Enable()
		}, w)

		fd.SetFilter(storage.NewExtensionFileFilter([]string{".txt", ".csv", ".log", ".md", ".json", ".xml", ".html", ".htm"}))
		fd.Resize(fyne.NewSize(760, 540))
		fd.Show()
	})

	saveBtn.OnTapped = func() {
		if utf8Data == nil {
			return
		}
		fd := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if writer == nil {
				return
			}
			defer writer.Close()

			_, err = writer.Write(utf8Data)
			if err != nil {
				dialog.ShowError(err, w)
				return
			}

			dialog.ShowInformation("Done",
				fmt.Sprintf("File saved as UTF-8.\nOriginal encoding: %s\nSize: %d bytes", detectedCharset, len(utf8Data)),
				w,
			)
		}, w)

		fd.SetFileName("output_utf8.txt")
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
		fd.Show()
	}

	previewScroll := container.NewVScroll(previewLabel)
	previewScroll.SetMinSize(fyne.NewSize(0, 200))

	content := container.NewVBox(
		openBtn,
		widget.NewSeparator(),
		fileLabel,
		encodingLabel,
		widget.NewSeparator(),
		widget.NewLabel("Preview (UTF-8):"),
		previewScroll,
		widget.NewSeparator(),
		saveBtn,
	)

	w.SetContent(content)
	w.ShowAndRun()
}

var charsetAliases = map[string]string{
	"GB-18030":    "gb18030",
	"GB-2312":     "gbk",
	"ISO-8859-1":  "windows-1252",
	"ISO-8859-9":  "windows-1254",
	"ISO-8859-15": "iso-8859-15",
}

func normalizeCharset(name string) string {
	if mapped, ok := charsetAliases[name]; ok {
		return mapped
	}
	return name
}

func decodeToUTF8(raw []byte, charset string) ([]byte, error) {
	if charset == "UTF-8" {
		return raw, nil
	}

	enc, err := htmlindex.Get(normalizeCharset(charset))
	if err != nil {
		return nil, fmt.Errorf("unsupported encoding %q: %w", charset, err)
	}

	reader := transform.NewReader(bytes.NewReader(raw), enc.NewDecoder())
	utf8Bytes, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("decode error: %w", err)
	}

	return utf8Bytes, nil
}
