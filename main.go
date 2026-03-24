package main

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"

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
	var sourceFileName string

	fileLabel := widget.NewLabel("尚未选择文件")
	fileLabel.Wrapping = fyne.TextWrapWord

	encodingLabel := widget.NewLabel("检测到的编码: -")
	encodingLabel.TextStyle = fyne.TextStyle{Bold: true}

	previewLabel := widget.NewLabel("")
	previewLabel.Wrapping = fyne.TextWrapWord

	saveBtn := widget.NewButton("保存为 UTF-8...", nil)
	saveBtn.Importance = widget.SuccessImportance
	saveBtn.Disable()

	openBtn := widget.NewButton("选择文件...", nil)
	openBtn.Importance = widget.HighImportance
	openBtn.OnTapped = func() {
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

			sourceFileName = reader.URI().Name()
			fileLabel.SetText(fmt.Sprintf("文件: %s (%d 字节)", sourceFileName, len(data)))

			detector := chardet.NewTextDetector()
			result, err := detector.DetectBest(data)
			if err != nil {
				encodingLabel.SetText("检测到的编码: 未知")
				dialog.ShowError(fmt.Errorf("编码检测失败: %w", err), w)
				return
			}

			detectedCharset = result.Charset
			encodingLabel.SetText(fmt.Sprintf("检测到的编码: %s (置信度: %d%%)", result.Charset, result.Confidence))

			converted, err := decodeToUTF8(data, detectedCharset)
			if err != nil {
				dialog.ShowError(fmt.Errorf("转码失败: %w", err), w)
				return
			}
			utf8Data = converted

			preview := string(utf8Data)
			if len(preview) > 500 {
				preview = preview[:500] + "\n... (已截断)"
			}
			previewLabel.SetText(preview)

			saveBtn.Enable()
		}, w)

		fd.SetFilter(storage.NewExtensionFileFilter([]string{".txt", ".csv", ".log", ".md", ".json", ".xml", ".html", ".htm"}))
		fd.Resize(fyne.NewSize(760, 540))
		fd.Show()
	}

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

			dialog.ShowInformation("完成",
				fmt.Sprintf("文件已保存为 UTF-8\n原始编码: %s\n大小: %d 字节", detectedCharset, len(utf8Data)),
				w,
			)
		}, w)

		ext := filepath.Ext(sourceFileName)
		name := strings.TrimSuffix(sourceFileName, ext)
		fd.SetFileName(name + "(utf8)" + ext)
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
		widget.NewLabel("预览 (UTF-8):"),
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
