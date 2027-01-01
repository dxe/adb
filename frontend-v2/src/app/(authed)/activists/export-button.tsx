'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import toast from 'react-hot-toast'
import { ChevronDown, Download } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import {
  apiClient,
  QueryActivistOptions,
  type ActivistColumnName,
} from '@/lib/api'
import { MAX_ACTIVIST_IDS_FILTER } from '@/lib/api/activists'
import {
  buildSelectionQueryOptions,
  withVisibleColumns,
} from './filter-api-query'
import { tsvToHtmlTable } from './tsv-to-html'

const menuItemClassName =
  'flex w-full items-center rounded px-2 py-1.5 text-sm hover:bg-muted transition-colors text-left disabled:pointer-events-none disabled:opacity-50'

interface ExportButtonProps {
  queryOptions: QueryActivistOptions
  /** The columns the table shows. An export carries exactly these. */
  visibleColumns: ActivistColumnName[]
  /**
   * The selected activists. While any are selected, exports cover only those
   * rows instead of everything the filters match.
   */
  selectedIds?: ReadonlySet<number>
}

export function ExportButton({
  queryOptions,
  visibleColumns,
  selectedIds,
}: ExportButtonProps) {
  const [isExporting, setIsExporting] = useState(false)
  const [isCopying, setIsCopying] = useState(false)
  const [isMenuOpen, setIsMenuOpen] = useState(false)
  const abortControllerRef = useRef<AbortController | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    abortControllerRef.current = controller
    return () => {
      controller.abort()
      abortControllerRef.current = null
    }
  }, [])

  const selectedCount = selectedIds?.size ?? 0
  const isSelectionExport = selectedCount > 0
  const tooManySelected = selectedCount > MAX_ACTIVIST_IDS_FILTER
  const exportFilenamePrefix = isSelectionExport
    ? 'activists-selected'
    : 'activists'

  const exportQueryOptions = useMemo<QueryActivistOptions>(() => {
    const options = withVisibleColumns(queryOptions, visibleColumns)
    return selectedIds && selectedIds.size > 0
      ? buildSelectionQueryOptions(options, [...selectedIds])
      : options
  }, [queryOptions, visibleColumns, selectedIds])

  // The spoke export uses the current filters but a server-selected column
  // set, so we send an empty columns array. The server hard-codes the spoke
  // columns and rejects a non-empty list.
  const spokeQueryOptions = useMemo<QueryActivistOptions>(
    () => ({
      ...exportQueryOptions,
      shape: { ...exportQueryOptions.shape, columns: [] },
    }),
    [exportQueryOptions],
  )

  const isBusy = isExporting || isCopying

  const runCopy = async ({ includeHeaders }: { includeHeaders: boolean }) => {
    if (isBusy || tooManySelected) return
    const controller = abortControllerRef.current
    if (!controller) return
    const { signal } = controller
    setIsCopying(true)
    // Start the request synchronously and hand the pending text to the
    // clipboard, rather than awaiting the export first: browsers only honor a
    // clipboard write while the click's user-activation grant is still live.
    const tsvPromise = apiClient.exportActivistsTsvText(
      exportQueryOptions,
      signal,
    )
    try {
      const [, tsv] = await Promise.all([
        writeTsvToClipboard(
          includeHeaders ? tsvPromise : tsvPromise.then(removeHeaderRow),
        ),
        tsvPromise,
      ])
      if (signal.aborted) return
      const rows = countDataRows(tsv)
      toast.success(
        `Copied ${rows.toLocaleString()} ${rows === 1 ? 'activist' : 'activists'} to clipboard`,
      )
    } catch (err) {
      if (signal.aborted) return
      console.error('Failed to copy activists to clipboard', err)
      toast.error(
        err instanceof Error && err.message
          ? `Failed to copy activists: ${err.message}`
          : 'Failed to copy activists. Please try again.',
      )
    } finally {
      if (!signal.aborted) setIsCopying(false)
    }
  }

  const runExport = async (
    fetchBlob: (signal: AbortSignal) => Promise<Blob>,
    filenamePrefix: string,
  ) => {
    if (isBusy || tooManySelected) return
    const controller = abortControllerRef.current
    if (!controller) return
    const { signal } = controller
    setIsExporting(true)
    let url: string | undefined
    try {
      const blob = await fetchBlob(signal)
      if (signal.aborted) return
      url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `${filenamePrefix}-${new Date().toISOString().slice(0, 10)}.csv`
      document.body.appendChild(a)
      a.click()
      a.remove()
    } catch (err) {
      if (signal.aborted) return
      console.error('Failed to export activists CSV', err)
      toast.error(
        err instanceof Error && err.message
          ? `Failed to export activists: ${err.message}`
          : 'Failed to export activists. Please try again.',
      )
    } finally {
      if (url) URL.revokeObjectURL(url)
      if (!signal.aborted) setIsExporting(false)
    }
  }

  return (
    <Popover open={isMenuOpen} onOpenChange={setIsMenuOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          className="h-12 gap-1"
          disabled={isBusy}
        >
          <Download className="h-4 w-4" />
          {isCopying
            ? 'Copying…'
            : isExporting
              ? 'Exporting…'
              : isSelectionExport
                ? 'Export selected'
                : 'Export'}
          <ChevronDown className="h-4 w-4" />
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-56 p-2" align="start">
        <div className="flex flex-col">
          {isSelectionExport && (
            <p className="px-2 pb-1.5 text-xs text-muted-foreground">
              {tooManySelected
                ? `At most ${MAX_ACTIVIST_IDS_FILTER.toLocaleString()} selected activists can be exported at once.`
                : `Exporting ${selectedCount.toLocaleString()} selected activist${selectedCount === 1 ? '' : 's'}.`}
            </p>
          )}
          <button
            type="button"
            className={menuItemClassName}
            disabled={tooManySelected}
            onClick={() => {
              setIsMenuOpen(false)
              runCopy({ includeHeaders: true })
            }}
          >
            Copy with headers
          </button>
          <button
            type="button"
            className={menuItemClassName}
            disabled={tooManySelected}
            onClick={() => {
              setIsMenuOpen(false)
              runCopy({ includeHeaders: false })
            }}
          >
            Copy without headers
          </button>
          <div role="separator" className="my-1 h-px bg-border" />
          <button
            type="button"
            className={menuItemClassName}
            disabled={tooManySelected}
            onClick={() => {
              setIsMenuOpen(false)
              runExport(
                (signal) =>
                  apiClient.exportActivistsCsv(exportQueryOptions, signal),
                exportFilenamePrefix,
              )
            }}
          >
            Download CSV
          </button>
          <button
            type="button"
            className={menuItemClassName}
            disabled={tooManySelected}
            onClick={() => {
              setIsMenuOpen(false)
              runExport(
                (signal) =>
                  apiClient.exportActivistsSpokeCsv(spokeQueryOptions, signal),
                `${exportFilenamePrefix}-spoke`,
              )
            }}
          >
            Download Spoke CSV
          </button>
        </div>
      </PopoverContent>
    </Popover>
  )
}

// Counts the data rows in a TSV export.
// A header row must be included, every row must be one line (values must not contain newlines)
// and every row must be newline-terminated (including the last one).
function countDataRows(tsv: string) {
  let newlines = 0
  for (let i = tsv.indexOf('\n'); i !== -1; i = tsv.indexOf('\n', i + 1)) {
    newlines++
  }
  return Math.max(newlines - 1, 0)
}

// Removes the first line of a TSV export, which is always the header row.
function removeHeaderRow(tsv: string) {
  return tsv.slice(tsv.indexOf('\n') + 1)
}

// Writes TSV to the clipboard via the async Clipboard API, as both plain text
// and an HTML table: spreadsheets accept either, but document editors such as
// Proton Docs only paste a table from HTML. The TSV is passed as a promise so
// the write can be issued before the export has finished downloading, keeping
// the user-activation grant that Safari requires. Browsers whose ClipboardItem
// rejects a pending value fall back to writeText (plain text only) once the
// TSV has arrived.
async function writeTsvToClipboard(tsv: Promise<string>) {
  if (!navigator.clipboard) {
    throw new Error('the clipboard is unavailable in this browser')
  }
  if (typeof ClipboardItem !== 'undefined') {
    try {
      await navigator.clipboard.write([
        new ClipboardItem({
          'text/plain': tsv.then((t) => new Blob([t], { type: 'text/plain' })),
          'text/html': tsv.then(
            (t) => new Blob([tsvToHtmlTable(t)], { type: 'text/html' }),
          ),
        }),
      ])
      return
    } catch (err) {
      console.warn('ClipboardItem write failed; falling back to writeText', err)
    }
  }
  await navigator.clipboard.writeText(await tsv)
}
