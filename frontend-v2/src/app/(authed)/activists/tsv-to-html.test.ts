import { describe, expect, it } from 'vitest'
import { tsvToHtmlTable } from './tsv-to-html'

function parseCells(html: string) {
  const doc = new DOMParser().parseFromString(html, 'text/html')
  return [...doc.querySelectorAll('tr')].map((row) =>
    [...row.querySelectorAll('td')].map((cell) => cell.textContent),
  )
}

describe('tsvToHtmlTable', () => {
  it('keeps every cell, including empty ones, without a trailing row', () => {
    expect(
      parseCells(tsvToHtmlTable('Name\tEmail\tPhone\nAna\t\t555\nBo\t\t\n')),
    ).toEqual([
      ['Name', 'Email', 'Phone'],
      ['Ana', '', '555'],
      ['Bo', '', ''],
    ])
  })

  it('escapes HTML in values', () => {
    const value = '<img src=x onerror="a()"> & &lt; \'José\''
    const html = tsvToHtmlTable(`Name\n${value}\n`)
    expect(html).not.toContain('<img')
    expect(parseCells(html)).toEqual([['Name'], [value]])
  })
})
