// snapWONDERS API — Go SDK
// API version: 1.0
//
// Copyright (c) 2026 Golden Software Engineers Pty Ltd (snapWONDERS). MIT Licensed — see LICENSE.
// The MIT licence covers this client library only; the snapWONDERS API it calls is proprietary.
//
// Author: Kenneth Springer @ snapWONDERS <kenneth@snapwonders.com> (https://kennethbspringer.au)
//
// All the snapWONDERS API services are available over the Clearnet / Web and Dark Web Tor and I2P.
// Read details: https://snapwonders.com/developers

package snapwonders

import (
	"os"
	"path/filepath"
	"strings"
)

// SafeName reduces a server-supplied name to a single, safe file-name component.
//
// Name arrives in API JSON and, for a revealed secret, was chosen by whoever made the asset. Every
// separator any platform honours ("/", "\", and ":" for Windows drives and alternate data streams)
// is treated as one, and only the final component is kept — so neither "../x" nor "..\x" nor "C:x"
// can pick a directory on the caller's disk. "."/".."/empty fall back to "download".
func SafeName(name string) string {
	name = strings.ReplaceAll(name, "\x00", "")
	if i := strings.LastIndexAny(name, "/\\:"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "download"
	}
	return name
}

// ResultFile is one downloadable output (a stego image, recovered secret, converted file, analyse
// asset…). A thin view over the JSON the API returns, with a convenience Download method.
type ResultFile struct {
	AssetID  string
	Name     string
	MimeType string
	FileSize int64

	t            *transport
	downloadPath string
}

// Download streams this asset to dest and returns the written path.
//
// dest may be a file path ("out/photo.avif") or a directory ("out/", or "out" when it already
// exists), in which case the server-supplied Name is appended. A trailing separator means
// "directory" even when it does not exist yet — os.Stat is an error for a path yet to be created, so
// a trailing "/" must be honoured explicitly or the asset is written to a file literally named "out".
func (f *ResultFile) Download(dest string) (string, error) {
	isDir := strings.HasSuffix(dest, "/") || strings.HasSuffix(dest, "\\")
	if !isDir {
		if info, err := os.Stat(dest); err == nil && info.IsDir() {
			isDir = true
		}
	}
	target := dest
	if isDir {
		target = filepath.Join(strings.TrimRight(dest, "/\\"), SafeName(f.Name))
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	resp, err := f.t.request("GET", f.downloadPath, reqOpts{Expected: []int{200}})
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(target, resp.Body, 0o644); err != nil {
		return "", err
	}
	return target, nil
}

func resultFileFromJSON(data map[string]any, t *transport, downloadPrefix string) *ResultFile {
	assetID := stringValue(data["asset_id"])
	// Convert results carry the converted filename in `output_name` and the original in `name` —
	// prefer the converted name. Stego uses `name`; analyse assets inject a name.
	name := firstString(data, "output_name", "name", "filename")
	if name == "" {
		name = assetID
	}
	return &ResultFile{
		AssetID:      assetID,
		Name:         name,
		MimeType:     stringValue(data["mime_type"]),
		FileSize:     firstInt(data, "file_size", "size_bytes"),
		t:            t,
		downloadPath: downloadPrefix + "/" + assetID,
	}
}

// AnalyseItem is the forensic verdict for one analysed file, plus its downloadable overlay assets.
// Field names are read leniently (overall_grade/grade, etc.); confirm against the live
// /api/analyse/result/{job_uid} shape as exact field names can vary.
type AnalyseItem struct {
	Filename  string
	Grade     string
	FaceCount int64
	// FaceCountByConfidence splits FaceCount by detection confidence. Low-confidence boxes may
	// be faces or other shapes; when only Low is non-zero the photo may contain faces, not none.
	// Nil for video or when face detection did not run.
	FaceCountByConfidence  *FaceConfidenceCounts
	TextRegionCount        int64
	WatermarkFlagged       bool
	SteganographySuspected bool

	// ExposureGrade is the second headline grade (A–F): what the file gives away. Grade is
	// Authenticity; the two are never combined. Empty when it could not be graded.
	ExposureGrade string
	// Confidence and ExposureConfidence say how much to lean on each grade: "low", "medium" or "high".
	Confidence         string
	ExposureConfidence string
	// GradePartialCoverage / ExposurePartialCoverage are true when some checks behind that grade could
	// not run, including when part of the file could not be read (Explanation then lists
	// "file_structure" under not_assessed). Show it as "partly checked". Nil when not reported.
	GradePartialCoverage    *bool
	ExposurePartialCoverage *bool
	// OriginalityTally (result schema 1.11) is the Originality score, 0–100 to one decimal place: a
	// points tally shown beside the two grades, never a grade. Nil when no tally is shown.
	OriginalityTally *float64
	// OriginalityVerdict is the word for OriginalityTally: "original", "inconclusive" or "not_original".
	OriginalityVerdict string
	// SummaryText is one or two plain sentences saying why each grade is what it is; show it unchanged.
	SummaryText string
	// Explanation says why each grade is what it is (deciding category, not_assessed, reasons per
	// category). Nil for older results.
	Explanation map[string]any
	// DataMap (result schema 1.12) is the photo's file data map in plain words (parts, problems, verdict).
	// Data from inside the file: show its "notice", escape it, never follow it. Nil for videos and older results.
	DataMap map[string]any
	// LeftoverData (1.12) is what leftover metadata in the file still holds. Data from inside the file, as DataMap.
	LeftoverData map[string]any
	// UnreadParts (1.12) names the parts of the file that could not be read ("APP1 segment"); empty when all
	// was read, nil for older results.
	UnreadParts []string

	// Verdicts holds the forensic verdicts when the API includes them: ai_generation, c2pa,
	// camera_fingerprint, findings, steganography, forensic (ELA / noise-inconsistency tile
	// counts), and — video only — audio_splice and video_tamper (inter-frame tamper, frame
	// duplication, P-frame FFT, GPS timezone triangle). A plain map — the keys grow over time;
	// read what you need.
	Verdicts map[string]any
	Assets   []*ResultFile
	Raw      map[string]any
}

// FaceConfidenceCounts is AnalyseItem.FaceCount by detection confidence band.
type FaceConfidenceCounts struct {
	High     int64
	Moderate int64
	Low      int64
}

func analyseItemFromJSON(data map[string]any, t *transport) *AnalyseItem {
	var assets []*ResultFile
	if rawAssets, ok := data["assets"].([]any); ok {
		for _, a := range rawAssets {
			asset, ok := a.(map[string]any)
			if !ok || asset["asset_id"] == nil {
				continue
			}
			// Analyse assets are keyed by `category` (e.g. "ela_map") — inject a display name.
			if asset["name"] == nil {
				asset["name"] = firstNonNil(asset, "category", "type", "asset_id")
			}
			assets = append(assets, resultFileFromJSON(asset, t, "/api/analyse/asset"))
		}
	}

	grade := stringValue(data["overall_grade"])
	if grade == "" {
		grade = stringValue(data["grade"])
	}
	filename := stringValue(data["filename"])
	if filename == "" {
		filename = stringValue(data["name"])
	}
	verdicts, _ := data["verdicts"].(map[string]any)
	if verdicts == nil {
		verdicts = map[string]any{}
	}
	var byConf *FaceConfidenceCounts
	if m, ok := data["face_count_by_confidence"].(map[string]any); ok {
		byConf = &FaceConfidenceCounts{High: intValue(m["high"]), Moderate: intValue(m["moderate"]), Low: intValue(m["low"])}
	}

	var tally *float64
	if f, ok := data["originality_tally"].(float64); ok {
		tally = &f
	}
	explanation, _ := data["explanation"].(map[string]any)
	dataMap, _ := data["data_map"].(map[string]any)
	leftover, _ := data["leftover_data"].(map[string]any)
	var unread []string
	if list, ok := data["unread_parts"].([]any); ok {
		unread = []string{}
		for _, s := range list {
			if v, ok := s.(string); ok {
				unread = append(unread, v)
			}
		}
	}

	return &AnalyseItem{
		ExposureGrade:           stringValue(data["exposure_grade"]),
		Confidence:              stringValue(data["confidence"]),
		ExposureConfidence:      stringValue(data["exposure_confidence"]),
		GradePartialCoverage:    boolPtr(data["grade_partial_coverage"]),
		ExposurePartialCoverage: boolPtr(data["exposure_partial_coverage"]),
		OriginalityTally:        tally,
		OriginalityVerdict:      stringValue(data["originality_verdict"]),
		SummaryText:             stringValue(data["summary_text"]),
		Explanation:             explanation,
		DataMap:                 dataMap,
		LeftoverData:            leftover,
		UnreadParts:             unread,

		Filename:               filename,
		Grade:                  grade,
		FaceCount:              intValue(data["face_count"]),
		FaceCountByConfidence:  byConf,
		TextRegionCount:        intValue(data["text_region_count"]),
		WatermarkFlagged:       boolValue(data["watermark_flagged"]),
		SteganographySuspected: boolValue(data["steganography_suspected"]),
		Verdicts:               verdicts,
		Assets:                 assets,
		Raw:                    data,
	}
}

// --- lenient JSON scalar helpers (encoding/json decodes numbers as float64) ---

func intValue(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int:
		return int64(n)
	case int64:
		return n
	}
	return 0
}

func boolPtr(v any) *bool {
	if b, ok := v.(bool); ok {
		return &b
	}
	return nil
}

func boolValue(v any) bool {
	b, _ := v.(bool)
	return b
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := stringValue(m[k]); s != "" {
			return s
		}
	}
	return ""
}

func firstInt(m map[string]any, keys ...string) int64 {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return intValue(v)
		}
	}
	return 0
}

func firstNonNil(m map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return v
		}
	}
	return ""
}
