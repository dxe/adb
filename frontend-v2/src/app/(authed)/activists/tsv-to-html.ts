const HTML_ESCAPES: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
}

/**
 * Converts TSV from the activists export to an HTML table. Values are never
 * quoted and never contain tabs or newlines (the server replaces them with
 * spaces), so splitting on those is sufficient.
 *
 * The header row uses plain <td> cells so that spreadsheets, which prefer HTML
 * over plain text when pasting, don't apply header formatting.
 */
export function tsvToHtmlTable(tsv: string) {
  const rows = tsv
    .replace(/\n$/, '')
    .split('\n')
    .map((line) => {
      const cells = line
        .replace(/[&<>]/g, (c) => HTML_ESCAPES[c])
        .split('\t')
        .map((cell) => `<td>${cell}</td>`)
      return `<tr>${cells.join('')}</tr>`
    })
  return `<meta charset="utf-8"><table><tbody>${rows.join('')}</tbody></table>`
}
