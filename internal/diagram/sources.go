package diagram

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"slices"
)

// SourceText is the text of one core file as validation admitted it. File is the name that the
// records of that file carry.
type SourceText struct {
	File string `json:"file"`
	Text string `json:"text"`
}

// fingerprintLength is the number of hexadecimal digits of a fingerprint.
const fingerprintLength = 12

// sourceTexts copies the admitted core sources of the active run, sorted by file name.
func (b *builder) sourceTexts() []SourceText {
	texts := make([]SourceText, 0, len(b.res.Sources))
	for _, source := range b.res.Sources {
		texts = append(texts, SourceText{File: b.relative(source.Path), Text: string(source.Bytes)})
	}
	slices.SortFunc(texts, func(x, y SourceText) int { return cmp.Compare(x.File, y.File) })
	return texts
}

// fingerprint identifies the source texts by a short hash of their names and contents, so that
// a reader can compare a page with the files on disk.
func fingerprint(texts []SourceText) string {
	hash := sha256.New()
	for _, source := range texts {
		hash.Write([]byte(source.File + "\x00" + source.Text + "\x00"))
	}
	return hex.EncodeToString(hash.Sum(nil))[:fingerprintLength]
}
