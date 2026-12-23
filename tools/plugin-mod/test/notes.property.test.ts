import * as fc from 'fast-check'
import { expect, test } from 'vitest'

import { noteDays, privateSites, publicUrl } from '../../../skill/engram/hooks/research/notes'

const hidden = privateSites('corp.example.com').hosts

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

const SECRETS = [
  'token',
  'access_token',
  'X-Amz-Signature',
  'apiKey',
  'PASSWORD',
  'oauth',
  'to%6ben',
  'sig',
  'jwt',
  'PHPSESSIONID',
  'sid',
  'code',
  'ticket',
  'otp',
  'pwd',
  'SAMLassertion',
  'client_secret',
  'credential',
  'passphrase',
  'passcode',
  'pass',
  '%E0%A4%A',
]
const secret = fc.constantFrom(...SECRETS)
// What a page can put into a link to reach the agent as text.
const text = fc.string({
  unit: fc.constantFrom('a', '"', "'", '<', '>', '`', '{', '\u65e5', '\ud83d\ude00', '\ud83d'),
  maxLength: 6,
})
const plain = fc.constantFrom('q', 'page', 'v', 'lang')
const query = fc
  .array(fc.tuple(fc.constantFrom('&', ';'), fc.oneof(plain, secret), fc.oneof(fc.webQueryParameters(), fc.constant('eyJhbGciOi.eyJzdWIi.c2ln'), text)), { maxLength: 3 })
  .map(ps => (ps.length ? `?${ps.map(([sep, name, value]) => `${name}=${value}${sep}`).join('')}` : ''))

const url = fc
  .record({
    scheme: fc.constantFrom('http://', 'https://', 'HTTPS://', 'ftp://', '//', 'https:/', 'https:\\\\'),
    login: fc.constantFrom('', '', '', 'user@', 'user:pw@', ':pw@', 'example.com:80@'),
    host,
    dot: fc.constantFrom('', '', '.', '..'),
    port: fc.oneof(fc.constant(''), fc.nat(70_000).map(p => `:${p}`)),
    path: fc.oneof(fc.constant(''), fc.webPath(), text.map(t => `/${t}`)),
    query,
    fragment: fc.oneof(fc.constant(''), fc.webFragments().map(f => `#${f}`)),
  })
  .map(u => u.scheme + u.login + u.host + u.dot + u.port + u.path + u.query + u.fragment)

const SECRET =
  /token|secret|signature|key|passw|passphrase|passcode|auth|credential|session|jwt|otp|assertion|^(sig|sid|code|ticket|pwd|pass)$/i

test('publicUrl returns nothing, or a URL that can leave the session', async () => {
  await fc.assert(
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
      const names = read.search.slice(1).split(/[&;]/).map(pair => decodeURIComponent(pair.split('=', 1)[0] ?? ''))
      expect(names.filter(n => SECRET.test(n))).toEqual([])
      expect(name).toBe(new URL(raw.trim()).hostname.replace(/\.$/, ''))
      expect(out).toMatch(/^[!-~]+$/)
      expect(out).not.toMatch(/["'<>`{}]|eyJ/)
      expect(publicUrl(out, hidden)).toBe(out)
    }),
    { numRuns: 5000 },
  )
})

test.each(SECRETS)('publicUrl returns nothing for a parameter named %s', name => {
  expect(publicUrl(`https://example.com/a?q=1&${name}=x`, hidden)).toBeUndefined()
})

test('publicUrl keeps the path and the query of a public page', async () => {
  await fc.assert(
    fc.property(publicHost, fc.webPath(), plain, fc.nat(), (h, path, name, value) => {
      const page = `${(path || '/').replaceAll("'", '%27')}?${name}=${value}`
      expect(publicUrl(`http://${h}${page}#part`, hidden)).toBe(`https://${h.toLowerCase()}${page}`)
    }),
  )
})

test('publicUrl returns nothing for a URL that fetch_source does not take', () => {
  const page = 'https://example.com/'
  expect(publicUrl(page.padEnd(2048, 'a'), hidden)).toHaveLength(2048)
  expect(publicUrl(page.padEnd(2049, 'a'), hidden)).toBeUndefined()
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
