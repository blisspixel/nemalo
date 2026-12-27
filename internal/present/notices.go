package present

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type standingNotice struct {
	id   string
	text string
}

// standingNotices maps verbatim boilerplate limitation, disclaimer, and
// standing rights sentences to stable notice identifiers. Record-specific
// findings, warnings, retractions, stale bindings, and errors are excluded.
var standingNotices = []standingNotice{
	// Discovery and catalog evaluation
	{id: "notice.discovery.search_metadata_only", text: "Discovery metadata only; download availability is not resolved."},
	{id: "notice.discovery.gutenberg_catalog_file", text: "This file is catalog metadata. It does not include ebook bytes or a rights statement."},
	{id: "notice.discovery.gutenberg_local_catalog", text: "This row is from a local Project Gutenberg catalog file. Nemalo did not query the Gutenberg website."},
	{id: "notice.discovery.gutenberg_no_files", text: "The catalog row does not list files, checksums, or a download URL, so nothing is offered for acquisition."},
	{id: "notice.discovery.gutenberg_rights_us", text: "The row does not state rights. Project Gutenberg's permissions are US-based and are not applied to the book by this record."},
	{id: "notice.discovery.catalog_not_check", text: "Catalog metadata is not a check of the ebook bytes, a scan, or edition identity."},
	{id: "notice.discovery.gutenberg_xml_no_network", text: "This record is one bibliographic file from gutenberg.pglaf.org. Reading it does not query the Gutenberg website and does not transfer an ebook."},
	{id: "notice.discovery.gutenberg_extent_not_hash", text: "The record provides no checksum. A declared extent is not a hash and may differ from the response length."},
	{id: "notice.discovery.gutenberg_rights_statement", text: "The rights sentence is the record's statement. It is not a file-level rights decision."},
	{id: "notice.discovery.gutenberg_non_epub_omitted", text: "Formats other than the pinned EPUB cache objects are listed and are not acquired."},
	{id: "notice.discovery.gutenberg_summaries_omitted", text: "Generated summaries in the record are not stored."},
	{id: "notice.discovery.source_metadata_untrusted", text: "Source metadata is untrusted evidence, not independent verification of rights, edition identity, quality, safety, or completeness."},
	{id: "notice.discovery.public_candidates_unprobed", text: "Public file candidates are not downloaded or probed. Availability, DRM, and file-level rights remain unverified."},
	{id: "notice.discovery.item_rights_not_per_file", text: "Item-level rights and license statements do not automatically apply to every file, translation, cover, or recording."},
	{id: "notice.discovery.transport_checksums_only", text: "Source MD5/SHA-1 values describe transport integrity only; no content SHA-256 or security scan has been performed."},
	{id: "notice.discovery.openlibrary_editions_page", text: "This is one page of edition records for the selected work. Reading it does not download a file."},
	{id: "notice.discovery.openlibrary_ocaid_only", text: "An Archive identifier is listed only when that edition's ocaid names one. Work-level ia identifiers are not read."},
	{id: "notice.discovery.openlibrary_search_unused", text: "Search availability, and the first Archive identifier on a work, are not used."},
	{id: "notice.discovery.openlibrary_archive_not_permission", text: "A listed Archive identifier is not download permission. Evaluate that edition to read the Archive item."},
	{id: "notice.discovery.openlibrary_authors_omitted", text: "Author records on an edition are identifiers and were not requested."},
	{id: "notice.discovery.arxiv_length_only", text: "arXiv publishes no checksum or size for a PDF. Its length is the one the host declares when asked, and the transfer checks it; the SHA-256 Nemalo measures identifies the bytes it received."},
	{id: "notice.discovery.arxiv_license_latest", text: "The license is arXiv's record for the latest version. It is applied only when the selected version is that one."},
	{id: "notice.discovery.arxiv_preprint_distinct", text: "A preprint, its later versions, and its published article are distinct works of record, not one file."},
	{id: "notice.discovery.pmc_attribution", text: "Source: NIH NLM NCBI PubMed Central (PMC) Article Datasets. NLM does not endorse Nemalo."},
	{id: "notice.discovery.pmc_version_change", text: "Article-version objects can change or be removed. These observations do not necessarily reflect the most current data available from NLM. MD5 checks transport integrity; measured SHA-256 identifies the acquired bytes."},
	{id: "notice.discovery.oapen_attribution_scope", text: "OAPEN metadata and bitstream declarations are untrusted evidence, not verification of rights, edition identity, safety, or completeness."},
	{id: "notice.discovery.oapen_original_only", text: "Size and MD5 are source claims until a transfer measures the bytes. Only an ORIGINAL bitstream is listed."},
	{id: "notice.discovery.oapen_bitstream_rights", text: "Bitstream code and dc.rights.uri are file declarations. They are separate from item rights and from an open access statement."},
	{id: "notice.discovery.oapen_fixed_handle", text: "Keyword search is not used. The handle prefix 20.500.12657 and host library.oapen.org are the only OAPEN destination."},
	{id: "notice.discovery.openalex_untrusted", text: "OpenAlex metadata is untrusted evidence, not verification of rights, edition identity, or completeness."},
	{id: "notice.discovery.openalex_locations_legacy", text: "Locations are OpenAlex's claims. Nemalo opened none of them; only an explicit pmc: or arxiv: identifier can be evaluated and acquired."},
	{id: "notice.discovery.openalex_oa_locations", text: "Locations are OpenAlex's claims. Allowlisted open-access PDFs with a recognized open license may be acquired directly or via an explicit pmc:, arxiv:, or oapen: identifier."},
	{id: "notice.discovery.openalex_location_license", text: "A location's license and version describe that copy only, as OpenAlex states them."},
	{id: "notice.discovery.openalex_licenses_subset", text: "Licenses and article flags are provider declarations, not scientific endorsement, safety or semantic completeness. Only known Creative Commons declarations in the open-access subset are offered for acquisition; redistribution remains subject to the article's terms."},

	// Acquisition and recordings
	{id: "notice.acquisition.untrusted_intake", text: "Untrusted intake only. File rights, DRM, malware safety, and semantic completeness are not established."},
	{id: "notice.acquisition.recording_track_order", text: "Track order, titles, and durations are source declarations and are not checked against the audio."},
	{id: "notice.acquisition.recording_untrusted_track", text: "Each track is untrusted intake. A no-detection scan is not proof of safety, and rights are not resolved per file."},
	{id: "notice.acquisition.recording_resume_partial", text: "A partial recording is retained for review. Resume keeps completed tracks; an interrupted track is retained and fetched again under a new name."},
	{id: "notice.acquisition.recording_resume_scan", text: "A track kept by resume keeps the scan result recorded when it was acquired."},

	// Assessment, scanner, and inventory
	{id: "notice.assessment.limited_checks", text: "Limited checks do not establish safety, semantic completeness, or edition quality."},
	{id: "notice.assessment.media_scope", text: "PDF page trees and active content are examined without reading page content; MP3 frames are indexed and M4B and M4A samples located; audio is decoded only by an installed FFmpeg with --decode."},
	{id: "notice.assessment.epub_tokenizer", text: "EPUB text counts are tokenizer measurements, not rendered pages or proof of complete text."},
	{id: "notice.scanner.no_safety_guarantee", text: "No antivirus guarantees safety; signature freshness and internal scan coverage are not independently verified."},
	{id: "notice.scanner.external_settings", text: "External scanner cloud and sample-submission settings apply; Nemalo does not change them."},
	{id: "notice.doctor.tool_availability", text: "Tool availability is not scan evidence. The full report is nemalo doctor --json."},
	{id: "notice.inventory.par2_declarations", text: "Set IDs and filenames are declarations. Protected files are never opened or verified, and recovery capacity is not assessed."},
	{id: "notice.inventory.par2_partial_headers", text: "Only bounded main, file-description, and creator packet bodies are checksummed. Parity, input-slice-checksum, and unknown bodies stay unread and unchecked."},
	{id: "notice.inventory.par2_traversal", text: "Header traversal starts at byte zero and does not resynchronize damaged data. Missing files or recovery completeness cannot be inferred."},
	{id: "notice.inventory.par2_verify_declarations", text: "Set IDs and filenames are untrusted declarations. Verification reads only regular files already enumerated in the same folder as the PAR2 set."},
	{id: "notice.inventory.par2_verify_checksums", text: "MD5 and IEEE CRC32 are PAR2 format checksums only, never security or library identities. Parity recovery slices remain unread and no repair is performed."},
	{id: "notice.inventory.par2_verify_no_authority", text: "Verification grants no import, publication, or cleanup authority; recovery files stay preserved."},

	// Managed library operations
	{id: "notice.library.state_control_metadata_only", text: "Control metadata only. Content was not imported, checked, opened, or deleted."},
	{id: "notice.library.import_preserves_source", text: "Import copies the assessed bytes and preserves the source. Nothing is deleted."},
	{id: "notice.library.import_checked_criteria", text: "checked requires an EPUB, a PDF whose page tree was walked and whose active content was fully examined and empty, an MP3 whose frames were indexed without damage or truncation, or an M4B or M4A whose every sample was located inside its media data, with limited checks passed and a scan that reported no detections. Other results stay in review."},
	{id: "notice.library.review_not_safe", text: "Review is not a safety guarantee. PDF page content, audio decoding, archive extraction, and cleanup are not part of this operation."},
	{id: "notice.library.epub_id_not_merge", text: "An EPUB package identifier is recorded evidence. It does not merge files or assign a recording or track."},
	{id: "notice.library.dir_sync_supported", text: "File and directory entries are synced on writes where supported by the operating system."},
	{id: "notice.library.dir_sync_fallback", text: "File sync is required. Directory-entry durability across power loss depends on the filesystem."},
	{id: "notice.library.dir_durability", text: "Directory-entry durability across power loss depends on the filesystem."},
	{id: "notice.library.ingest_preserves_folder", text: "The folder and its archives are preserved. Nothing is moved or deleted; cleanup is a separate, later step."},
	{id: "notice.library.ingest_supported_formats", text: "Only EPUB, PDF, MP3, M4B, and M4A files, completed intake packets, and supported archive members are imported. RAR, 7z, split ZIPs, and nested ZIPs need installed 7-Zip. Unsupported variants stay listed."},
	{id: "notice.library.ingest_archive_bounds", text: "Each outer archive tree has four archive levels, 10,000 members, and a shared 1 GiB copy allowance including failed attempts. Complete supported nested sets use the same checked adapters and shared bounds; uncertain sets remain preserved."},
	{id: "notice.library.ingest_no_detection_not_safe", text: "Each import is assessed and journaled like library import. A no-detection scan is not proof of safety."},
	{id: "notice.library.check_readonly", text: "Check verifies sizes and SHA-256 of stored and held bytes. It does not rescan, repair, move, or delete anything."},
	{id: "notice.library.check_review_possible", text: "A healthy library can still hold review items: limited checks and scans are evidence, not a safety guarantee."},
	{id: "notice.library.check_external_files", text: "Files outside assets/ and cleanup/ in the library folder are yours and are not examined."},
	{id: "notice.library.rescan_scope", text: "Only holdings in review for a missing, unavailable, or incomplete scan are scanned. Their limited checks run again first."},
	{id: "notice.library.rescan_skips_findings", text: "A previous detection or other findings stay in review and are not rescanned."},
	{id: "notice.library.rescan_no_detection_not_safe", text: "A no-detection result is not proof the file is safe. Stored files are never changed."},
	{id: "notice.library.cleanup_held_only", text: "Only files whose exact bytes the library holds, with stored bytes verified, move. Everything else stays, with its reason."},
	{id: "notice.library.cleanup_holding_area", text: "Moved sources go to the library's cleanup holding area and can be restored. library purge removes held copies the library holds, after its own preview."},
	{id: "notice.library.cleanup_archives", text: "An archive moves only when every member is a directory or a held file, with complete container accounting. Supported trees may contain covered standalone archives and complete volume sets. Every original source set moves together; unsupported or uncertain sets stay. Intake packets move as their receipt, intent, and content."},
	{id: "notice.library.restore_no_overwrite", text: "Files return to their original paths in the cleanup's folder. An existing different file is never replaced; its held copy stays as a conflict."},
	{id: "notice.library.restore_verified_removal", text: "A held copy is removed only after the restored copy is verified as a separate file. Directory-entry durability depends on the filesystem."},
	{id: "notice.library.purge_held_only", text: "Purge removes only held copies whose exact bytes are a current holding whose stored bytes verify, and archives whose every member is. The library's own copy is never touched."},
	{id: "notice.library.purge_zip_accounting", text: "A ZIP must still account for all its bytes. Unsupported or unaccounted archive data stays available to restore, including after an older purge is resumed."},
	{id: "notice.library.purge_permanent", text: "A purged file cannot be restored from the holding area; restore reports it as purged. Receipts, intents, and anything not held stay."},
	{id: "notice.library.compact_preserves_assets", text: "Compaction keeps the latest canonical holding record per asset and replaces superseded history with one SHA-256 checkpoint operation; stored assets and receipts are never moved or deleted."},
	{id: "notice.library.compact_schema_v2", text: "Applied compaction upgrades journal.jsonl to schema_version 2 (64 MiB operations.jsonl and 128 MiB holdings.jsonl limits). Earlier executables that support only schema_version 1 refuse the upgraded library cleanly with a newer-Nemalo message."},
	{id: "notice.library.compact_blocks_open_ops", text: "Compaction refuses libraries with pending import or rescan intents or open cleanup operations."},
	{id: "notice.library.export_snapshot_rights", text: "Rights and edition metadata are not established by a byte-identity catalog; unknown."},
	{id: "notice.library.handout_copy_isolated", text: "This is a copy. Changes a reader or player makes to it do not reach the library, and library audit does not watch it."},
	{id: "notice.library.opening_not_reading", text: "Opening a file in another application is not evidence of reading or listening."},
	{id: "notice.library.list_journal_only", text: "Recorded declarations, not a fresh byte, registry, rights or safety check. Stored content and acquisition receipt paths are not opened."},
	{id: "notice.library.recordings_declared_order", text: "Track order, titles, and declared durations are source declarations. Complete means every declared position is held, not that the audio was checked."},
	{id: "notice.library.recordings_listing_not_listening", text: "Listing a recording is not evidence that anyone listened to it."},
	{id: "notice.library.recordings_byte_identities", text: "Byte identities compare complete declared track sequences by the asset hashes in the journal, not a fresh integrity check. They preserve source and narration declarations and do not relate different encodings or track divisions."},
	{id: "notice.library.recordings_metadata_redacted", text: "Private intake paths and transfer URLs are omitted. Recording byte identities are journal evidence, and narrator credits are not authorship."},
	{id: "notice.library.recordings_timing_librivox", text: "Probed timing indexes MPEG frames or MP4 sample tables without decoding. Provider narrators and narrations come only from a LibriVox project that names the Archive item back. Explicit user declarations are separate evidence; nothing is inferred from titles."},
	{id: "notice.library.narration_assertion_only", text: "This is a user's assertion over exact held recording selections, not provider evidence or proof of the same reading. The declaration changes only relationship statements; prior rescan recovery is separate."},
	{id: "notice.library.narration_journal_sync", text: "A relationship write is one synced journal fact. Directory-entry power-loss durability depends on the filesystem."},
	{id: "notice.library.related_shared_id_only", text: "A group means the holdings share one stated identifier, not that they hold the same text, edition, or bytes. Nothing is merged."},
	{id: "notice.library.related_unconfirmed_ids", text: "Identifiers are copied from EPUB packages and from source metadata at acquisition, and are not confirmed against a registry. Titles, authors, and text are never compared."},
	{id: "notice.library.related_distinct_editions", text: "Files of one source item can be different editions or formats; versions of one paper are distinct works of record. Tracks of a recording are listed by library recordings, not here."},
	{id: "notice.library.related_isbn_grouping", text: "An ISBN-10 and the ISBN-13 that carries it relate as one edition, under the ISBN-13."},
	{id: "notice.library.related_narration_assertions", text: "User narration relationships are explicit library-scoped assertions over matching ordered-asset selections. They remain separate from provider narration evidence and establish no rights or scan disposition."},
	{id: "notice.library.collection_exact_selection", text: "An item is resolved only by an exact source and file, or recording format, recorded at acquisition. Titles and identifiers are not matched."},
	{id: "notice.library.collection_held_definition", text: "Held means the library records those bytes; library check verifies them. A source may have changed since."},
	{id: "notice.library.collection_recheck_on_acquire", text: "Each item is evaluated again at its source before any download, exactly as acquire does; a source that changed or withdrew a file fails that item only."},
	{id: "notice.library.collection_diff_declarations", text: "This compares exact declared selections and notes, not upstream changes, rights, asset bytes, or expected transfers. Acquisition still evaluates each source freshly."},
	{id: "notice.library.collection_diff_non_destructive", text: "Removed selections do not remove holdings, notes, or sources. This comparison writes nothing."},
	{id: "notice.library.collection_diff_hashes", text: "Hashes identify the manifest bytes read; the result does not freeze later edits. Review the acquisition preview before applying an updated collection."},

	// Citation, reading lists, notes, and jobs snapshots
	{id: "notice.citation.recorded_metadata", text: "Recorded holding metadata (byte_status remains not_revalidated) supplemented by verified EPUB OPF or PDF XMP/Info package declarations when held as an EPUB or PDF. Receipt paths are not opened and no network or scanner runs."},
	{id: "notice.citation.projected_fields", text: "Projected fields come strictly from declared OPF metadata (including EPUB Accessibility 1.1) or PDF catalog XMP and /Info Author metadata; PDF /CreationDate and /ModDate, audio formats, and narrator ID3 tags are never projected."},
	{id: "notice.citation.redacted_privacy", text: "Private intake paths and transfer URLs are omitted. Bibliographic type document is an explicit export fallback, and ambiguous authors, dates, or publishers stay in the sidecar."},
	{id: "notice.citation.unambiguous_fallback", text: "Only unambiguous recorded title, language and classified ISBN/DOI values are exported. Author, date, publisher, edition label and bibliographic type remain unknown; document is a generic export fallback."},
	{id: "notice.readinglist.handoff_only", text: "External provider links are handoff references only, never loan receipts, local holdings, or availability guarantees."},
	{id: "notice.readinglist.explicit_asset_id", text: "External titles are never matched to local holdings by title string; only explicit sha256 asset IDs open offline."},
	{id: "notice.readinglist.open_provider_url", text: "External provider URLs open without network pre-fetching, redirects, or patron credentials inside Nemalo."},
	{id: "notice.readinglist.open_local_handoff", text: "Local holdings open via a verified read-only handoff copy, leaving the library asset unchanged."},
	{id: "notice.notes.annotations_only", text: "Exported notes are annotations and never establish book ownership, loan entitlement, or full-text validity."},
	{id: "notice.notes.corroborated_id_link", text: "Notes link to a holding only by corroborated edition identifiers (ISBN/DOI), never by title or author strings alone."},
	{id: "notice.narration.journal_only_evidence", text: "Journal-only retrieval is historical evidence; source probing and library check report current stored-byte gaps separately."},
	{id: "notice.collection.untrusted_intake", text: "Downloads are untrusted intake. Run library ingest on the intake directory to assess and import them."},
	{id: "notice.collection.retained_attempt", text: "A retained attempt is never removed or reused; rename or remove it to try that item again."},
	{id: "notice.jobs.observation_interval", text: "Recorded outcomes over an observation interval, not an atomic snapshot, live owner check or proof that unfinished work is progressing. Job locks are not probed."},
	{id: "notice.jobs.declarations_not_permission", text: "Relationships are declarations or current recorded packet provenance, never library permission, fresh stored-byte checks, safety or consumption evidence."},
	{id: "notice.jobs.unbound_omitted", text: "Unbound legacy jobs are omitted. Empty results do not prove that no unbound work exists. Acquisition associations need an available canonical holdings view."},
	{id: "notice.jobs.missing_state_unchanged", text: "Missing state stays missing; abandoned jobs, torn tails, expired history and control files are never changed or pruned. Filesystem calls can stall beyond the deadline."},
	{id: "notice.jobs.ordering_limit", text: "Ordering is newest recorded creation time within observed records, with an ID tie-break. Incomplete traversal cannot establish global recency or absence."},

	// Content access, locate, search, audio, and evidence
	{id: "notice.content.plain_source_text", text: "Plain source text, not rendered layout, a summary, or proof of reading."},
	{id: "notice.content.reading_order_not_chapters", text: "Reading-order documents are not necessarily chapters. No page counts inferred."},
	{id: "notice.content.css_not_reconstructed", text: "CSS visibility, typography, images, and semantic completeness are not reconstructed."},
	{id: "notice.content.text2_omissions", text: "Images, tables, mathematics, embedded media, and hidden content are omitted and located in gaps; CSS and semantic completeness are not reconstructed."},
	{id: "notice.content.structured_extraction", text: "Source-bound extraction or original member bytes, not rendered layout, a summary, or proof of reading."},
	{id: "notice.content.nav_entries", text: "Declared navigation entries are not spine documents. A truncated result or a spine boundary is not the end of a declared range."},
	{id: "notice.content.page_labels", text: "Page labels are the EPUB's declared page markers. They are not screen pages, chapters, or proof of a match to a print edition."},
	{id: "notice.content.no_safety_or_consumption", text: "No antivirus scan, safety guarantee, reading history, or consumption acknowledgement."},
	{id: "notice.content.returned_units_only", text: "Returned units identify this range only. Other listed units are inventory, not proof they were read. End markers do not establish whole-work coverage or understanding."},
	{id: "notice.content.delivery_not_evidence", text: "Delivery is not evidence of reading or understanding."},
	{id: "notice.content.pdf_stream_order", text: "Text is in content-stream order. Reading order across columns, layout, and hyphenation are not reconstructed."},
	{id: "notice.content.pdf_layout_grouped", text: "Text lines and paragraphs are grouped from glyph positions and widths; multi-column reading order and semantic layout are not verified."},
	{id: "notice.content.pdf_physical_pages", text: "Unit index is the zero-based physical page index; page_label is the printed label the document declares, if any."},
	{id: "notice.content.pdf_no_ocr", text: "No OCR: a scanned page reports no_text_layer. Font codes without a Unicode mapping are located gaps, never guessed."},
	{id: "notice.content.locate_normalized", text: "Normalized locate applied case, whitespace, quote, dash, and hyphen folding; check matched_text and applied_folds against exact source bytes."},
	{id: "notice.content.search_simple_case_fold", text: "Words match with Unicode simple case fold. This is not NFKC, mark stripping, stemming, or full case fold, so \u00df does not match ss and \u0130 does not match i."},
	{id: "notice.content.search_whole_word", text: "Every word must occur as a whole word in the same EPUB document or PDF page. One hit is returned for each matching unit."},
	{id: "notice.content.search_offline_scope", text: "Only epub-text/2 and pdf-text/1 are searched. There is no OCR, audio transcription, model, network call, or index."},
	{id: "notice.content.search_not_exhaustive", text: "complete false means this result is not an exhaustive search and is not an unqualified not-found."},
	{id: "notice.content.search_cursor_readonly", text: "A hit cursor opens in content read. Search writes nothing and records no reading."},
	{id: "notice.content.audio_mpeg_indexed", text: "MPEG audio frames are indexed from their headers, not decoded. Encoded sample positions are not verified playback times."},
	{id: "notice.content.audio_mp4_located", text: "MP4 samples are located from the sample tables, not decoded. Encoded timing is the sum of declared sample durations; edit lists and encoder priming are not applied."},
	{id: "notice.content.audio_untrusted_tags", text: "Tags, info frames, chapters, encoder delay, and padding are untrusted declarations."},
	{id: "notice.content.audio_single_track", text: "One read covers one track. Declared track order and completeness across files are reported by library recordings, not here."},
	{id: "notice.content.audio_units_only", text: "Units only: hand the file to a player with library open or export. No byte ranges are served."},
	{id: "notice.content.audio_retrieval_only", text: "Source retrieval only. Caller interpretations are separate and are neither accepted nor stored. Audio bytes are not a transcript."},
	{id: "notice.content.mp4_packets_raw", text: "Original encoded packets and an untrusted source sample entry, not a playable M4B container or decoded waveform."},
	{id: "notice.content.mp4_packets_ticks", text: "Packet ordinals and declared media decode ticks are not PCM samples or edited player times. Decoder initialization, preroll, presentation mapping and PCM equivalence are not verified."},
	{id: "notice.content.mp4_packets_untrusted", text: "Chapters, titles, and other item text are untrusted declarations."},
	{id: "notice.content.mp4_packets_budget", text: "Each call prepares a verified private copy up to 2 GiB and rehashes the original. Temporary disk may approach 2 GiB; original-source reads may approach 4 GiB even for a small result."},
	{id: "notice.content.mp4_packets_cap", text: "Packet data is bounded to 64 KiB and 128 packets; initialization to 16 KiB. Rights, safety, semantic completeness and consumption are not established."},
	{id: "notice.content.pcm_decode_derived", text: "Explicit full sequential FFmpeg decode to mono signed 16-bit little-endian output. Downmix, quantization, selected output rate and decoder trimming are part of this derived representation."},
	{id: "notice.content.pcm_samples_unverified", text: "Samples identify actual decoder output, not original packets, chapters or independently established edited presentation times. Source header values remain declarations, including possible unknown-duration sentinels."},
	{id: "notice.content.pcm_budget", text: "Every call can prepare 2 GiB private disk, read 4 GiB of original bytes and 2 GiB of private revalidation, and stream up to 8 GiB PCM before returning at most 64 KiB WAV. No full waveform is stored."},
	{id: "notice.content.pcm_limits", text: "A five-minute ceiling and output/thread/input limits do not establish an OS sandbox or measure aggregate child memory and cumulative internal file reads. Rights, safety, semantic completeness and consumption remain unknown."},
	{id: "notice.evidence.excerpt_substring", text: "The excerpt is an exact substring of extracted text. A span wider than 240 bytes is clipped, so the excerpt can be shorter than the span."},
	{id: "notice.evidence.check_journals_only", text: "Checks library identity, holding digest, and metadata digest from committed journals only."},
	{id: "notice.evidence.check_no_paths_or_permissions", text: "Does not return quotations, file paths, URLs, or decoder/filesystem permissions."},
	{id: "notice.evidence.requires_read", text: "Evidence requires a managed holding and an explicit bounded read. No interpretation or reading history is stored."},
	{id: "notice.evidence.not_reverified", text: "Metadata is recorded declaration evidence; retrieved bytes are revalidated independently. Rights, safety and semantic completeness remain unknown."},
	{id: "notice.evidence.stale_not_reopened", text: "Stored asset bytes, extractor outputs, and retrieval payloads were not re-opened or verified; replay with content read --evidence-reference to confirm."},
	{id: "notice.evidence.reference_permissions", text: "A reference compares content and selection; it grants no filesystem, network or decoder permission. Repeat the selection explicitly; a continuation selects the next range."},
}

var (
	noticeByRaw     map[string]string
	noticeByDisplay map[string]string
)

func init() {
	noticeByRaw = make(map[string]string, len(standingNotices))
	noticeByDisplay = make(map[string]string, len(standingNotices)*2)
	for _, entry := range standingNotices {
		noticeByRaw[entry.text] = entry.id
		noticeByDisplay[Line(entry.text)] = entry.id
		noticeByDisplay[words(entry.text)] = entry.id
	}
}

var compactTextPrefixes = []string{
	"Limitation: ",
	"Limit: ",
	"Evidence limit: ",
}

var protectedNoticePrefixes = []string{
	"Finding: ",
	"Review: ",
	"Warning: ",
	"Stale binding: ",
	"Budget exceeded: ",
	"Not established: ",
	"Error: ",
}

func matchStandingNoticeLine(line string, allowUnprefixed bool) (string, bool) {
	for _, protected := range protectedNoticePrefixes {
		if strings.HasPrefix(line, protected) {
			return "", false
		}
	}
	if allowUnprefixed {
		if id, ok := noticeByDisplay[line]; ok {
			return id, true
		}
	}
	for _, prefix := range compactTextPrefixes {
		if body, ok := strings.CutPrefix(line, prefix); ok {
			if id, ok := noticeByDisplay[body]; ok {
				return id, true
			}
		}
	}
	return "", false
}

// CompactTextNotices replaces exact registered standing limitation and rights
// boilerplate lines with a single summary pointer line while leaving findings,
// warnings, errors, stale bindings, and non-standing notices in full.
func CompactTextNotices(rendered string) string {
	if rendered == "" {
		return rendered
	}
	trimmed := strings.TrimSuffix(rendered, "\n")
	if trimmed == "" {
		return rendered
	}
	lines := strings.Split(trimmed, "\n")
	lastDeliveryLine := -1
	for i, line := range lines {
		if line == "Delivery is not evidence of reading or understanding." {
			lastDeliveryLine = i
		}
	}
	kept := make([]string, 0, len(lines))
	seen := map[string]bool{}
	omitted := 0
	for i, line := range lines {
		if line == "Delivery is not evidence of reading or understanding." && i != lastDeliveryLine {
			kept = append(kept, line)
			continue
		}
		allowUnprefixed := lastDeliveryLine < 0 || i == lastDeliveryLine
		if id, ok := matchStandingNoticeLine(line, allowUnprefixed); ok {
			seen[id] = true
			omitted++
			continue
		}
		kept = append(kept, line)
	}
	if omitted == 0 {
		return rendered
	}
	ids := sortedNoticeIDs(seen)
	var b strings.Builder
	if len(kept) > 0 {
		b.WriteString(strings.Join(kept, "\n"))
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "Notices: %d standard notice(s) omitted (%s); omit --quiet for full text.\n", omitted, strings.Join(ids, ", "))
	return b.String()
}

// CompactJSONLimitations removes exact registered standing notices from any
// "limitations" string array inside data and returns the transformed payload
// along with sorted deduplicated notice identifiers.
func CompactJSONLimitations(data any) (any, []string) {
	if data == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return data, nil
	}
	dec := json.NewDecoder(bytes.NewReader(encoded))
	dec.UseNumber()
	var decoded any
	if err := dec.Decode(&decoded); err != nil {
		return data, nil
	}
	seen := map[string]bool{}
	compactJSONNode(decoded, seen)
	if len(seen) == 0 {
		return data, nil
	}
	return decoded, sortedNoticeIDs(seen)
}

func compactJSONNode(node any, seen map[string]bool) {
	switch v := node.(type) {
	case map[string]any:
		for key, child := range v {
			// Preserve recorded intent snapshots verbatim instead of compacting historical metadata.
			if key == "intent" {
				continue
			}
			if key == "limitations" {
				if arr, ok := child.([]any); ok {
					filtered := make([]any, 0, len(arr))
					for _, elem := range arr {
						if s, ok := elem.(string); ok {
							if id, matched := noticeByRaw[s]; matched {
								seen[id] = true
								continue
							}
						}
						filtered = append(filtered, elem)
					}
					v[key] = filtered
					continue
				}
			}
			compactJSONNode(child, seen)
		}
	case []any:
		for _, child := range v {
			compactJSONNode(child, seen)
		}
	}
}

func sortedNoticeIDs(seen map[string]bool) []string {
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
