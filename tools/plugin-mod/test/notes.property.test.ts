import * as fc from 'fast-check'
import { expect, test } from 'vitest'

import { noteDays, privateHosts, publicUrl } from '../../../skill/engram/hooks/research/notes'

const hidden = privateHosts('corp.example.com')

const label = fc.stringMatching(/^[a-zA-Z][a-zA-Z0-9-]{0,8}[a-zA-Z0-9]$/)
const publicHost = fc.tuple(label, fc.constantFrom('com', 'dev', 'org', 'example.net')).map(p => p.join('.'))
const octet = fc.nat(255)
const address = fc.oneof(
  fc.ipV4(),
  fc.ipV4Extended(),
  fc.ipV6().map(ip => `[${ip}]`),
  fc.nat(0xffffffff).map(String),
  fc.tuple(octet, octet).map(([a, b]) => `${a}.0x${b.toString(16)}`),
)
const localName = fc
  .tuple(fc.constantFrom('', 'nas.', 'a.b.'), fc.constantFrom('localhost', 'local', 'internal', 'lan', 'home.arpa'))
  .map(p => p.join(''))
const privateHost = fc.constantFrom('corp.example.com', 'wiki.corp.example.com', 'WIKI.Corp.example.com')
const host = fc.oneof(publicHost, address, localName, privateHost)

const secret = fc.constantFrom('token', 'access_token', 'X-Amz-Signature', 'apiKey', 'PASSWORD', 'oauth', 'to%6ben', 'sig')
const plain = fc.constantFrom('q', 'page', 'v', 'lang')
const query = fc
  .array(fc.tuple(fc.oneof(plain, secret), fc.webQueryParameters()), { maxLength: 3 })
  .map(ps => (ps.length ? `?${ps.map(p => p.join('=')).join('&')}` : ''))

const url = fc
  .record({
    scheme: fc.constantFrom('http://', 'https://', 'HTTPS://', 'ftp://', '//', 'https:/', 'https:\\\\'),
    login: fc.constantFrom('', '', '', 'user@', 'user:pw@', ':pw@', 'example.com:80@'),
    host,
    dot: fc.constantFrom('', '', '.', '..'),
    port: fc.oneof(fc.constant(''), fc.nat(70_000).map(p => `:${p}`)),
    path: fc.oneof(fc.constant(''), fc.webPath()),
    query,
    fragment: fc.oneof(fc.constant(''), fc.webFragments().map(f => `#${f}`)),
  })
  .map(u => u.scheme + u.login + u.host + u.dot + u.port + u.path + u.query + u.fragment)

const SECRET = /token|secret|signature|key|password|passwd|auth|credential|^sig$/i

test('publicUrl returns nothing, or a URL that can leave the session', () => {
  fc.assert(
    fc.property(fc.oneof({ weight: 5, arbitrary: url }, { weight: 1, arbitrary: fc.string() }), raw => {
      const out = publicUrl(raw, hidden)
      if (out === undefined) return
      const read = new URL(out)
      const name = read.hostname
      expect(read.protocol).toBe('https:')
      expect([read.username, read.password, read.hash]).toEqual(['', '', ''])
      expect(name).not.toMatch(/^\[|^[\d.]+$|\.$/)
      expect(name).toContain('.')
      expect(name).not.toMatch(/(^|\.)(localhost|local|internal|lan|home\.arpa)$/)
      expect(name === hidden[0] || name.endsWith(`.${hidden[0]}`)).toBe(false)
      expect([...read.searchParams.keys()].filter(k => SECRET.test(k))).toEqual([])
      expect(name).toBe(new URL(raw.trim()).hostname.replace(/\.$/, ''))
      expect(publicUrl(out, hidden)).toBe(out)
    }),
    { numRuns: 5000 },
  )
})

test('publicUrl keeps the path and the query of a public page', () => {
  fc.assert(
    fc.property(publicHost, fc.webPath(), plain, fc.nat(), (h, path, name, value) => {
      const page = `${path || '/'}?${name}=${value}`
      expect(publicUrl(`http://${h}${page}#part`, hidden)).toBe(`https://${h.toLowerCase()}${page}`)
    }),
  )
})

test.each([
  [1, 1],
  [3650, 3650],
  [0, 90],
  [3651, 90],
  [-1, 90],
  [1.5, 90],
  ['30', 90],
  [undefined, 90],
])('noteDays(%s) is %i', (value, days) => {
  expect(noteDays(value)).toBe(days)
})
