package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/present"
)

func (m *model) requestDownload() tea.Cmd {
	if m.input.Value() != m.submittedInput {
		m.status = "Item changed. Evaluate again before selecting a download."
		m.resize()
		return nil
	}
	if m.lastEvaluation != nil && m.lastEvaluation.OpenAccess != nil {
		m.status = "An OpenAlex work is discovery only. Press e on a location with a pmc:, arxiv:, or oapen: identifier, then Enter."
		m.resize()
		return nil
	}
	if strings.TrimSpace(m.secondary.Value()) == "" {
		m.status = "Enter a new intake folder first (Ctrl+N)."
		m.resize()
		return nil
	}
	if m.lastEvaluation != nil && m.lastEvaluation.Source == "gutenberg" && m.lastEvaluation.ID == m.submittedInput && len(m.lastEvaluation.Files) == 0 {
		ctx, cancel := context.WithCancel(m.ctx)
		m.cancel = cancel
		m.id++
		id := m.id
		m.busy = true
		m.status = "Requesting one Gutenberg bibliographic record. Escape cancels. This does not download an ebook."
		m.resize()
		item := m.submittedInput
		return func() tea.Msg {
			data, err := m.service.EvaluateGutenbergFiles(ctx, item)
			return result{id, data, err}
		}
	}
	sourceID := m.submittedInput
	if m.lastEvaluation != nil && m.lastEvaluation.OpenLibraryEdition == m.submittedInput && discovery.ValidArchiveID(m.lastEvaluation.ID) {
		sourceID = m.lastEvaluation.ID
	}
	// An unversioned arXiv identifier acquires the version evaluate resolved.
	if m.lastEvaluation != nil && discovery.ValidArxivID(m.submittedInput) && discovery.ValidArxivID(m.lastEvaluation.ID) {
		paper, _, _ := discovery.SplitArxivID(m.submittedInput)
		if resolved, _, _ := discovery.SplitArxivID(m.lastEvaluation.ID); resolved == paper {
			sourceID = m.lastEvaluation.ID
		}
	}
	if m.lastEvaluation != nil && discovery.ValidPMCID(m.submittedInput) && discovery.ValidPMCID(m.lastEvaluation.ID) {
		paper, _, _ := discovery.SplitPMCID(m.submittedInput)
		if resolved, _, _ := discovery.SplitPMCID(m.lastEvaluation.ID); resolved == paper {
			sourceID = m.lastEvaluation.ID
		}
	}
	request := acquisition.Request{SourceID: sourceID, File: m.entries[m.selected].sourceID, Output: m.secondary.Value(), MaxBytes: acquisition.DefaultMaxBytes(m.entries[m.selected].sourceID)}
	if err := request.Validate(); err != nil {
		m.status = fmt.Sprintf("Acquisition error: %s", present.Error(err))
		m.outcome = outcomeFailed
		m.resize()
		return nil
	}
	abs, err := filepath.Abs(request.Output)
	if err != nil {
		m.status = fmt.Sprintf("Acquisition error: %s", present.Error(err))
		m.outcome = outcomeFailed
		return nil
	}
	request.Output = abs
	// An existing packet for this file with intent and no receipt is an
	// interrupted transfer: d reviews resuming it instead of a new download.
	request.Resume = interruptedPacket(abs)
	if request.Resume && (discovery.ValidPMCID(sourceID) || discovery.ValidArxivID(sourceID) || discovery.ValidOAPENID(sourceID)) {
		m.status = "This provider cannot resume. The interrupted packet is retained; choose a new intake directory."
		m.outcome = outcomeFailed
		m.resize()
		return nil
	}
	m.downloadReview, m.confirmReport, m.confirmStatus = &request, m.report, m.status
	m.input.Blur()
	m.secondary.Blur()
	m.evidence = true
	m.status = "Review acquisition. Enter confirms; Escape returns without downloading."
	if request.Resume {
		if discovery.ValidGutenbergID(request.SourceID) {
			m.setReport(fmt.Sprintf("Resume an interrupted Gutenberg transfer\n\nSource: %s\nSelected file: %s\nIntake packet: %s\n\nRequests the bibliographic record again, then only the missing bytes, on condition that the source still serves the same file (If-Range with the strong validator recorded before the first transfer). A different reply, a missing validator, or changed declarations leave the packet untouched.\n\nThe whole file is then verified against the recorded response length, inspected, scanned, and receipted as one transfer. The record has no checksum.\n\nEnter resumes. Escape returns without downloading.\n", request.SourceID, request.File, request.Output))
		} else {
			m.setReport(fmt.Sprintf("Resume an interrupted transfer\n\nSource: %s\nSelected file: %s\nIntake packet: %s\n\nRequests fresh Archive metadata, then only the missing bytes, on condition that the source still serves the same file (If-Range with the strong validator recorded before the first transfer). A different reply, a weak validator, or changed declarations leave the packet untouched.\n\nThe whole file is then verified against the declared size and checksums, inspected, scanned, and receipted as one transfer.\n\nEnter resumes. Escape returns without downloading.\n", request.SourceID, request.File, request.Output))
		}
		m.appendGuide(guideResumeReview)
		m.viewport.GotoTop()
		m.resize()
		return nil
	}
	if discovery.ValidOAPENID(request.SourceID) {
		m.setReport(fmt.Sprintf("Acquire one OAPEN Library file\n\nSource: %s\nSelected file: %s\nNew intake directory: %s\nMaximum transfer: %d bytes\n\nReads this handle again from library.oapen.org and downloads the selected ORIGINAL bitstream by its UUID. TEXT, THUMBNAIL, EXPORT and other bundles are not acquired. Size and MD5 are source claims; the transfer checks them and records measured SHA-256. The bitstream code and rights URI are declarations, separate from item rights. An interrupted packet is retained and cannot be resumed.\n\nRuns local assessment and the installed scanner. This is untrusted intake, not checked publication. Existing output is refused.\n\nEnter acquires this exact selection. Escape returns without writing.\n", request.SourceID, request.File, request.Output, request.MaxBytes))
	} else if discovery.ValidPMCID(request.SourceID) {
		m.setReport(fmt.Sprintf("Acquire one PMC article version\n\nSource: %s\nSelected file: %s\nNew intake directory: %s\nMaximum transfer: %d bytes\n\nReads fresh version metadata from pmc-oa-opendata.s3.amazonaws.com, then checks the exact PDF size and MD5 and records measured SHA-256. Open-access and known Creative Commons declarations are required. NLM is the source of the data and does not endorse Nemalo. Version objects can change; this observation may not reflect current NLM data.\n\nRuns local assessment and the installed scanner. This is untrusted intake, not checked publication. Existing output is refused. Interrupted packets are retained and cannot be resumed.\n\nEnter acquires this exact selection. Escape returns without writing.\n", request.SourceID, request.File, request.Output, request.MaxBytes))
	} else if discovery.ValidArxivID(request.SourceID) {
		m.setReport(fmt.Sprintf("Acquire one arXiv paper version\n\nSource: %s\nSelected file: %s\nNew intake directory: %s\nMaximum transfer: %d bytes\n\nReads the paper's arXiv record again, then downloads this version's PDF from export.arxiv.org at one request every three seconds. arXiv publishes no checksum: the transfer must be exactly the length the host declares, and Nemalo records the SHA-256 it measures. An interrupted transfer cannot be resumed.\n\nCreates intent.json, transfer.json, content.pdf, and receipt.json on success. Existing output is refused. An interrupted packet is kept.\n\nRuns local structure checks without rendering or execution, then scans the downloaded bytes once with the installed scanner, if one is installed. A detection moves the file to the Nemalo quarantine instead of intake. This is untrusted intake, not checked publication. The license applies only when this is the latest version.\n\nEnter acquires this exact selection. Escape returns without writing.\n", request.SourceID, request.File, request.Output, request.MaxBytes))
	} else if discovery.ValidGutenbergID(request.SourceID) {
		m.setReport(fmt.Sprintf("Acquire one Gutenberg EPUB\n\nSource: %s\nSelected file: %s\nNew intake directory: %s\nMaximum transfer: %d bytes\n\nRequests the bibliographic record again from gutenberg.pglaf.org, then one EPUB that record names. The record has no checksum. The declared extent may differ from the response length; the transfer checks the response length and stays inside the byte budget. A response without a strong validator cannot be resumed.\n\nCreates intent.json, transfer.json, content.epub, and receipt.json on success. Existing output is refused. An interrupted packet is kept.\n\nRuns local structure checks without rendering or execution, then scans the downloaded bytes once with the installed scanner, if one is installed. A detection moves the file to the Nemalo quarantine instead of intake. This is untrusted intake, not checked publication. The rights sentence is the record's statement.\n\nEnter acquires this exact selection. Escape returns without writing.\n", request.SourceID, request.File, request.Output, request.MaxBytes))
	} else {
		m.setReport(fmt.Sprintf("Acquire one source file\n\nSource: %s\nSelected file: %s\nNew intake directory: %s\nMaximum transfer: %d bytes\n\nRequests fresh Archive metadata and one permitted file, with checked HTTPS delivery destinations. Requires declared size and checksum. The selected source statements remain unverified rights evidence.\n\nCreates intent.json, transfer.json, content with its format suffix, and receipt.json on success. Existing output is refused. An interrupted packet is kept; choosing it again with d reviews resuming it.\n\nRuns local structure checks without rendering or execution, then scans the downloaded bytes once with the installed scanner, if one is installed. A detection moves the file to the Nemalo quarantine instead of intake and offers the item's other files. This is untrusted intake, not checked publication.\n\nEnter acquires this exact selection. Escape returns without writing.\n", request.SourceID, request.File, request.Output, request.MaxBytes))
	}
	m.appendGuide(guideDownloadReview)
	m.viewport.GotoTop()
	m.resize()
	return nil
}

func (m *model) confirmDownload(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.Keystroke() {
	case "ctrl+c":
		return tea.Quit
	case "esc":
		m.downloadReview, m.recordingReview = nil, nil
		m.setReport(m.confirmReport)
		m.status = m.confirmStatus
		m.confirmReport, m.confirmStatus, m.evidence = "", "", false
		m.resize()
		return m.focusForm()
	case "pgup", "pgdown":
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return cmd
	case "enter":
		ctx, cancel := context.WithCancel(m.ctx)
		m.cancel = cancel
		m.id++
		id := m.id
		m.busy = true
		m.confirmReport, m.confirmStatus = "", ""
		m.status = "Acquiring to untrusted intake. Escape cancels; partial output is retained."
		m.setReport("")
		m.populate(nil)
		m.resize()
		if m.recordingReview != nil {
			request := *m.recordingReview
			m.recordingReview = nil
			request.Progress = m.trackProgress()
			m.status = "Acquiring every track to untrusted intake. Escape cancels; completed tracks are kept for a resume."
			return func() tea.Msg { data, err := m.service.AcquireRecording(ctx, request); return result{id, data, err} }
		}
		request := *m.downloadReview
		m.downloadReview = nil
		request.Progress = m.trackProgress()
		return func() tea.Msg { data, err := m.service.Acquire(ctx, request); return result{id, data, err} }
	}
	return nil
}

func (m *model) reviewingDownload() bool {
	return m.downloadReview != nil || m.recordingReview != nil
}

// recordingFor returns the declared recording that holds file in the item
// evaluated last, if it can be acquired as a whole.
func (m *model) recordingFor(file string) *discovery.Recording {
	if m.lastEvaluation == nil || m.lastEvaluation.ID != m.submittedInput || m.input.Value() != m.submittedInput {
		return nil
	}
	for i, r := range m.lastEvaluation.Recordings {
		for _, t := range r.Tracks {
			if t.File == file && r.Acquirable {
				return &m.lastEvaluation.Recordings[i]
			}
		}
	}
	return nil
}

// requestRecording reviews acquiring every track of the recording that holds
// the selected file. Nothing is requested until Enter.
func (m *model) requestRecording() {
	if m.input.Value() != m.submittedInput {
		m.status = "Item changed. Evaluate again before selecting a download."
		m.resize()
		return
	}
	if strings.TrimSpace(m.secondary.Value()) == "" {
		m.status = "Enter a new intake folder first (Ctrl+N)."
		m.resize()
		return
	}
	recording := m.recordingFor(m.entries[m.selected].sourceID)
	// The review shows the declared total, so the budget is exactly that total;
	// a recording over the 16 GiB maximum is refused here, before review.
	request := acquisition.RecordingRequest{SourceID: m.submittedInput, Format: recording.Format, Output: m.secondary.Value(), MaxBytes: recording.Bytes}
	if err := request.Validate(); err != nil {
		m.status = fmt.Sprintf("Acquisition error: %s", present.Error(err))
		m.outcome = outcomeFailed
		m.resize()
		return
	}
	abs, err := filepath.Abs(request.Output)
	if err != nil {
		m.status = fmt.Sprintf("Acquisition error: %s", present.Error(err))
		m.outcome = outcomeFailed
		return
	}
	request.Output = abs
	m.recordingReview, m.confirmReport, m.confirmStatus = &request, m.report, m.status
	m.input.Blur()
	m.secondary.Blur()
	m.evidence = true
	m.status = "Review acquisition. Enter confirms; Escape returns without downloading."
	m.setReport(fmt.Sprintf("Acquire every track of one recording\n\nSource: %s\nRecording: %s, %d track(s), %d declared bytes\nTrack order from: %s\nNew recording directory: %s\nBudget: the declared total, at most 16 GiB\n\nRequests fresh Archive metadata, then each track in declared order as its own intake packet (0001, 0002, ...), with the same checks, scan, and quarantine as a single file. A detection stops the recording. recording.json is written only when every track has a receipt.\n\nAn interrupted recording is retained; acquire --recording with --resume keeps completed tracks. Track order and titles are source declarations. This is untrusted intake, not checked publication.\n\nEnter acquires this recording. Escape returns without writing.\n", present.Exact(request.SourceID), present.Exact(recording.Format), len(recording.Tracks), recording.Bytes, present.Words(recording.OrderSource), present.Exact(request.Output)))
	m.appendGuide(guideRecordingReview)
	m.viewport.GotoTop()
	m.resize()
}

// acquisitionStatus summarizes the scan outcome of a completed intake.
func acquisitionStatus(antivirus, guidance string) string {
	switch antivirus {
	case "no_detections_reported":
		return "Downloaded to untrusted intake. The scan reported no detections; import can record it as checked."
	case "not_scanned":
		return "Downloaded to untrusted intake without a scan."
	}
	status := "Downloaded to untrusted intake. Scan " + strings.ReplaceAll(antivirus, "_", " ") + "; the file counts as unscanned."
	if guidance != "" {
		status += " " + guidance
	}
	return status
}

// offerOtherFiles restores the evaluated item's file list without the
// detected file, so the user can choose another file deliberately. Nothing is
// requested until the user reviews and confirms a new download.
func (m *model) offerOtherFiles(r acquisition.Result) {
	m.status = "Detection: the download was not kept as intake. Choose another file (F6, then d) or edit the Item to evaluate another source."
	if m.lastEvaluation == nil || r.Intent == nil || m.lastEvaluation.ID != r.Intent.Request.SourceID {
		return
	}
	others := *m.lastEvaluation
	others.Files = nil
	for _, f := range m.lastEvaluation.Files {
		if f.Name != r.Intent.Request.File {
			others.Files = append(others.Files, f)
		}
	}
	m.populate(others)
	m.evidence = true
}

// interruptedPacket reports whether dir holds an acquisition's intent and
// transfer records without a receipt. The service decides whether its bytes
// can actually be resumed.
func interruptedPacket(dir string) bool {
	_, intent := os.Stat(filepath.Join(dir, "intent.json"))
	_, transfer := os.Stat(filepath.Join(dir, "transfer.json"))
	_, receipt := os.Stat(filepath.Join(dir, "receipt.json"))
	return intent == nil && transfer == nil && os.IsNotExist(receipt)
}
