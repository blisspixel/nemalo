package cli

import (
	"errors"
	"strings"

	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/present"
)

func cmdSearch(rc *runCtx) int {
	query := strings.Join(rc.flags.Args(), " ")
	src, order, limit, offset := rc.v.source, rc.v.sortOrder, rc.v.limit, rc.v.offset
	if src == "all" {
		if order != discovery.OrderRelevance || offset != 0 {
			return rc.write(nil, errors.New("--source all searches each source by relevance from its first result; use one source to sort or page"), 2)
		}
		if strings.TrimSpace(query) == "" || len(query) > 1000 || limit < 1 || limit > 50 {
			return rc.write(nil, errors.New("search requires QUERY and limit 1-50"), 2)
		}
		data, err := rc.service.SearchAll(rc.ctx, query, limit)
		if err != nil {
			return rc.write(data, err, 1)
		}
		return rc.write(data, nil, 0)
	}
	if src != "openlibrary" && src != "archive" && src != "gutenberg" && src != "openalex" && src != "librivox" && src != "europepmc" {
		return rc.write(nil, errors.New("search source must be openlibrary, archive, gutenberg, openalex, librivox, europepmc, or all"), 2)
	}
	if src == "gutenberg" {
		if order != discovery.OrderRelevance && order != discovery.OrderIdentifier {
			return rc.write(nil, errors.New("gutenberg search order must be relevance or identifier"), 2)
		}
	} else if order != discovery.OrderRelevance && ((order != discovery.OrderIdentifier && order != discovery.OrderDownloads) || src != "archive") {
		return rc.write(nil, errors.New("search order must be relevance, or identifier or downloads with --source archive"), 2)
	}
	if strings.TrimSpace(query) == "" || len(query) > 1000 || limit < 1 || limit > 50 || offset < 0 || offset > 10000 {
		return rc.write(nil, errors.New("search requires QUERY, limit 1-50, and offset 0-10000"), 2)
	}
	if (src == "openalex" || src == "europepmc") && (offset%limit != 0 || offset+limit > 10000) {
		return rc.write(nil, errors.New("OpenAlex and Europe PMC page by page number: --offset must be a multiple of --limit within the first 10000 results"), 2)
	}
	data, err := rc.service.SearchSourceOrdered(rc.ctx, src, query, order, limit, offset)
	if err != nil {
		if rc.v.jsonMode {
			return rc.write(data, err, 1)
		}
		return rc.write(nil, err, 1)
	}
	return rc.write(data, nil, 0)
}

func cmdEvaluate(rc *runCtx) int {
	id := ""
	if rc.flags.NArg() == 1 {
		id = rc.flags.Arg(0)
	}
	archiveID := discovery.ValidArchiveID(id)
	gutenbergID := discovery.ValidGutenbergID(id)
	workID := discovery.ValidOpenLibraryWork(id)
	editionID := discovery.ValidOpenLibraryEdition(id)
	arxivID := discovery.ValidArxivID(id)
	pmcID := discovery.ValidPMCID(id)
	oapenID := discovery.ValidOAPENID(id)
	workDOI := discovery.ValidOpenAlexWork(id) || discovery.ValidDOI(id)
	if rc.flags.NArg() != 1 || (!archiveID && !gutenbergID && !workID && !editionID && !arxivID && !pmcID && !oapenID && !workDOI) {
		return rc.write(nil, errors.New("evaluate requires exactly one archive:ITEM, gutenberg:NUMBER, arxiv:ID[vN], pmc:PMCnumber[.version], oapen:20.500.12657/N, openalex:WORK, doi:DOI, or openlibrary:WORK or openlibrary:EDITION identifier"), 2)
	}
	if rc.v.listFiles && rc.v.listEditions {
		return rc.write(nil, errors.New("evaluate accepts either --files or --editions"), 2)
	}
	if (rc.visited("limit") || rc.visited("offset")) && !rc.v.listEditions {
		return rc.write(nil, errors.New("evaluate --limit and --offset apply to --editions"), 2)
	}
	if rc.v.listEditions {
		if !workID {
			return rc.write(nil, errors.New("evaluate --editions requires one openlibrary:WORK identifier"), 2)
		}
		if rc.v.limit < 1 || rc.v.limit > 50 || rc.v.offset < 0 || rc.v.offset > 10000 {
			return rc.write(nil, errors.New("evaluate --editions requires --limit 1-50 and --offset 0-10000"), 2)
		}
		data, err := rc.service.EvaluateOpenLibraryEditions(rc.ctx, id, rc.v.limit, rc.v.offset)
		if err != nil {
			return rc.write(data, err, 1)
		}
		return rc.write(data, nil, 0)
	}
	if workID {
		return rc.write(nil, errors.New("an Open Library work has no selected edition; use evaluate openlibrary:WORK --editions"), 2)
	}
	var data discovery.Evaluation
	var err error
	if rc.v.listFiles {
		if !gutenbergID {
			return rc.write(nil, errors.New("evaluate --files fetches one gutenberg:NUMBER bibliographic record"), 2)
		}
		data, err = rc.service.EvaluateGutenbergFiles(rc.ctx, id)
	} else {
		data, err = rc.service.Evaluate(rc.ctx, id)
	}
	if err != nil {
		return rc.write(data, err, 1)
	}
	budget := int64(assessment.MaxMP4Bytes)
	return rc.next(rc.write(data, nil, 0), present.NextAfterEvaluation(data, acquisition.Eligible(data, budget)))
}

func cmdCatalogFetch(rc *runCtx) int {
	if rc.flags.NArg() != 1 || rc.flags.Arg(0) != "gutenberg" || rc.v.output == "" {
		return rc.write(nil, errors.New("use catalog fetch gutenberg --output FILE"), 2)
	}
	data, err := rc.service.FetchGutenbergCatalog(rc.ctx, rc.v.output)
	if err != nil {
		return rc.write(data, err, 1)
	}
	return rc.write(data, nil, 0)
}

func cmdAcquire(rc *runCtx) int {
	if rc.flags.NArg() != 1 {
		return rc.write(nil, errors.New("use acquire archive:ITEM, gutenberg:NUMBER, arxiv:IDvN, pmc:PMCnumber.version, oapen:20.500.12657/N, doi:DOI, or openalex:WORK --file NAME --output NEW_DIRECTORY"), 2)
	}
	detection := rc.cfg.OnDetection
	if rc.visited("on-detection") {
		detection = rc.v.onDetection
	}
	fileLimit := rc.visited("max-file-bytes")
	recordingLimit := rc.visited("max-recording-bytes")
	if rc.v.resume && rc.v.sourceFile == "" && rc.v.recordingFormat == "" && !recordingLimit {
		return rc.write(nil, errors.New("--resume requires --file NAME or --recording FORMAT"), 2)
	}
	if rc.v.recordingFormat != "" || recordingLimit || (rc.v.resume && rc.v.sourceFile == "") {
		if rc.v.recordingFormat == "" || rc.v.sourceFile != "" || fileLimit {
			return rc.write(nil, errors.New("use acquire archive:ITEM --recording FORMAT --output DIRECTORY [--resume] [--max-recording-bytes N], without --file or --max-file-bytes"), 2)
		}
		recording := acquisition.RecordingRequest{
			SourceID: rc.flags.Arg(0), Format: rc.v.recordingFormat, Output: rc.v.output,
			MaxBytes: rc.v.maxRecording, Resume: rc.v.resume, NoScan: rc.v.noScan, OnDetection: detection,
		}
		if err := recording.Validate(); err != nil {
			return rc.write(nil, err, 2)
		}
		data, err := rc.service.AcquireRecording(rc.ctx, recording)
		if err != nil {
			return rc.write(data, err, 1)
		}
		return rc.guide(rc.write(data, nil, 0), recordingAntivirus(data), true)
	}
	budget := acquisition.DefaultMaxBytes(rc.v.sourceFile)
	if fileLimit {
		budget = rc.v.limits.FileBytes
	}
	request := acquisition.Request{
		SourceID: rc.flags.Arg(0), File: rc.v.sourceFile, Output: rc.v.output,
		MaxBytes: budget, NoScan: rc.v.noScan, OnDetection: detection, Resume: rc.v.resume,
	}
	if err := request.Validate(); err != nil {
		return rc.write(nil, err, 2)
	}
	data, err := rc.service.Acquire(rc.ctx, request)
	if err != nil {
		return rc.write(data, err, 1)
	}
	return rc.guide(rc.next(rc.write(data, nil, 0), present.NextAfterAcquisition(data, rc.cfg.Library)), data.Antivirus, true)
}

func cmdCollectionDiff(rc *runCtx) int {
	if rc.flags.NArg() != 2 {
		return rc.write(nil, errors.New("use collection diff BEFORE AFTER"), 2)
	}
	data, err := rc.service.CollectionDiff(rc.ctx, rc.flags.Arg(0), rc.flags.Arg(1))
	if err != nil {
		return rc.write(data, err, 1)
	}
	return rc.write(data, nil, 0)
}

func cmdCollectionStatus(rc *runCtx) int {
	var colFile, lib string
	switch rc.flags.NArg() {
	case 2:
		if rc.visited("library") {
			return rc.write(nil, errors.New("use either positional LIBRARY or --library, not both"), 2)
		}
		colFile, lib = rc.flags.Arg(0), rc.flags.Arg(1)
	case 1:
		if rc.cfg.Library != "" {
			colFile, lib = rc.flags.Arg(0), rc.cfg.Library
		}
	}
	if colFile == "" || lib == "" {
		return rc.write(nil, errors.New("use collection status COLLECTION [LIBRARY]"), 2)
	}
	data, err := rc.service.CollectionStatus(rc.ctx, lib, colFile)
	if err != nil {
		return rc.write(data, err, 1)
	}
	return rc.write(data, nil, 0)
}

func cmdCollectionAcquire(rc *runCtx) int {
	var colFile, lib string
	switch rc.flags.NArg() {
	case 2:
		if rc.visited("library") {
			return rc.write(nil, errors.New("use either positional LIBRARY or --library, not both"), 2)
		}
		colFile, lib = rc.flags.Arg(0), rc.flags.Arg(1)
	case 1:
		if rc.cfg.Library != "" {
			colFile, lib = rc.flags.Arg(0), rc.cfg.Library
		}
	}
	if colFile == "" || lib == "" || rc.v.output == "" {
		return rc.write(nil, errors.New("use collection acquire COLLECTION [LIBRARY] --output INTAKE [--apply]"), 2)
	}
	if rc.visited("plan") && (!rc.v.apply || rc.v.planDigest == "") {
		return rc.write(nil, errors.New("--plan requires --apply and a nonempty digest; omit both for a fresh preview"), 2)
	}
	detection := rc.cfg.OnDetection
	if rc.visited("on-detection") {
		detection = rc.v.onDetection
	}
	if detection != "" && detection != "quarantine" && detection != "delete" {
		return rc.write(nil, errors.New("--on-detection must be quarantine or delete"), 2)
	}
	if (rc.visited("max-recording-bytes") || rc.v.maxRecording != 0) && (rc.v.maxRecording < 1 || rc.v.maxRecording > acquisition.MaxRecordingBytes) {
		return rc.write(nil, errors.New("--max-recording-bytes must be between 1 and 8 GiB"), 2)
	}
	total := int64(0)
	if rc.visited("max-total-bytes") {
		if total = rc.v.limits.TotalBytes; total < 1 {
			return rc.write(nil, errors.New("--max-total-bytes must be at least 1"), 2)
		}
	}
	data, err := rc.service.CollectionAcquire(rc.ctx, app.CollectionAcquireRequest{
		Library: lib, Collection: colFile, Intake: rc.v.output, Apply: rc.v.apply,
		MaxTotalBytes: total, MaxRecordingBytes: rc.v.maxRecording, NoScan: rc.v.noScan,
		OnDetection: detection, Plan: rc.v.planDigest,
	})
	if err != nil {
		return rc.write(data, err, 1)
	}
	code := 0
	if data.Applied && !data.Complete {
		code = 1
	}
	return rc.write(data, nil, code)
}
