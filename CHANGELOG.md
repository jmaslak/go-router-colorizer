# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project uses
[semantic versioning](https://semver.org/spec/v2.0.0.html).

## 1.6.0

### Updated

- Support newer Ciena software versions' "ptp show"
- Support Ciena 'interface show' command

## 1.5.0

### Updated

- Updated go version to 1.27.5

## 1.5.0

### Added

- The Ciena `ntp show` table colorizes enabled servers' Admin State green, and
  their Server State green when Reach and red otherwise. For a server whose
  Admin State is not Ena, both columns are orange.

## 1.4.1

### Added

- The Ciena interface port show table colorizes Admin State green when Enabled
  and red otherwise, and Operational State green when Up and red otherwise.

## 1.4.0

### Added

- Ciena "Oper State", "IPv4 Operational State", and "IPv6 Operational State"
  rows are colorized green when Up and red otherwise.

## 1.3.0

### Added

- Arista `show interfaces transceiver` output with a channel column is
  colorized like the output without one.

### Changed

- Colorization is about eight times faster and allocates about a quarter as
  many objects, with byte for byte identical output. Each rule now carries a
  cheap necessary condition for its pattern, derived from the pattern itself,
  so a line reaches the regular expression engine only for the few rules that
  could match it. On the benchmark capture, one core went from 5.9 MB/s to
  47 MB/s.

### Fixed

- The LACP legend line "State: A = Active, P = Passive; ..." on Arista is no
  longer colorized red as if it were an RPKI cache state.

## 1.2.0

### Fixed

- IP address colorization doesn't affect color outside the IP address

## 1.1.1

### Updated

- Updated compiler version to go 1.26

## 1.1.0

### Added

- `-palette deuteranopia` (shorthand: `--cb`) selects a red/green colorblind
  friendly palette:
  "good" is bright blue instead of green, and IP address backgrounds avoid red
  and green. Library users get the same via `colorizer.SetPalette`.

## 1.0.0

- Updated IP colors, using yellow on red rather than gray on red for
  increased readability.

## 0.4.4

### Fixed

- Backspace on Cisco wasn't erasing typed text

## 0.4.3

### Fixed

- IOS XR version numbers should be colorized in "show version"

## 0.4.2

### Added

- Additional colorizing of some Arista errors
- Colorize version check (in router-colorizer itself)

## 0.4.1

### Fixed

- BGP table serial numbers were wrongly colorized
- "Restarted at" information was not colorized as it should have been

## 0.4.0

### Added

- A once-a-day check is performed to determine if `router-colorizer` needs
  to be updated.  If it does, the user is notified.
- Arista, Cisco, Juniper, and VyOS "show version" colorization.

### Changed

- No longer underline the first digit of 4 digit numbers (like years).

## 0.3.0

### Added

- `-cmd` runs a command directly and colorizes its standard output and
  standard error as they arrive, instead of requiring a shell pipeline.
  Arguments `router-colorizer` does not recognize are forwarded to the
  command, so `router-colorizer -cmd ssh router.example.com` replaces
  `ssh router.example.com | router-colorizer`. Standard input is passed
  through to the command unchanged, and the command's exit code becomes
  `router-colorizer`'s exit code.

## 0.2.1

### Fixed

- Text made of letters and `::` separators, such as the interface description
  `IX::PROD::CAB`, is no longer partly colorized as an IPv6 address. A candidate
  address must now start at the beginning of a token: any word character before
  it, not just a hex digit, rules it out. Previously the `D::CAB` inside
  `PROD::CAB` looked like an address, because `O` is not a hex digit.

## 0.2.0

### Changed

- CI and release workflows now use `actions/checkout@v6`, `actions/setup-go@v6`,
  `actions/upload-artifact@v6`, and `goreleaser/goreleaser-action@v7`, all of
  which run on Node.js 24, ahead of GitHub's removal of Node.js 20 from
  Actions runners. `setup-go` caching is disabled, since the module has no
  dependencies and thus no `go.sum` to key a cache on.

### Added

- Release builds for linux/riscv64, darwin/amd64, windows/amd64,
  windows/arm64, freebsd/amd64, and freebsd/arm64, in addition to the existing
  linux/amd64, linux/arm64, and darwin/arm64. `install.sh` now installs the
  darwin/amd64, linux/riscv64, and freebsd builds too; Windows builds are
  published but must be downloaded manually, since `install.sh` is a POSIX
  shell script.

### Fixed

- `-selfupdate` now requests `router-colorizer_windows_<arch>.exe`, matching
  the `.exe` suffix GoReleaser adds to Windows release assets. Previously it
  would have looked for an asset without the suffix and always reported no
  build available.

## 0.1.0

### Added

- Initial Go port of [App::RouterColorizer][perl] 1.242880, colorizing output
  from Arista EOS, Cisco IOS, Juniper Junos, VyOS, and Ciena devices.
- `colorizer.FormatText`, which colorizes a string or any fragment of a stream.
- `colorizer.FormatTextParallel`, which returns what `FormatText` returns while
  dividing the text at line endings across goroutines. `Filter` uses it for
  blocks large enough to be worth dividing, which excludes everything a live
  session produces, so interactive latency is unchanged.
- `colorizer.Filter`, which colorizes an `io.Reader` onto an `io.Writer` and
  writes out a partial line once it has gone idle, so that interactive prompts
  are not held back.
- `router-colorizer` command, a standard input to standard output filter, with
  `-flush-delay`, `-version`, and `-selfupdate`.
- Release builds for linux/amd64, linux/arm64, and darwin/arm64, published via
  GoReleaser on every `v*` tag, plus `install.sh` for installing the latest
  release with `curl | sh`.
- Test suite sharing its golden files with the Perl implementation, plus unit
  tests, a property fuzz target, and a benchmark.
- Recognition of `et-` Junos interface names, and of a channelized port's
  channel and logical unit, as in `et-0/0/1:0.0`. The Perl original colorizes
  neither.

### Fixed

Three defects in the Perl original are corrected here. None of them changes the
colorization of any captured output in the test suite.

- Nested colorization now restores the outer color in every case, rather than
  only when the inner reset happens to be surrounded by spaces. This affects
  re-colorizing already-colorized text.
- A Ciena alarm severity may now be padded with whitespace on either side. The
  Perl allows leading whitespace only for `critical`, `major`, `minor`, and
  `warning`, and trailing whitespace only for `info`, so an alarm padded on
  both sides is not colorized at all.
- Junos interface names and the Cisco `(connected)` suffix no longer accept a
  stray leading colon, which the Perl allows by writing `(:?` where `(?:` was
  meant.

[perl]: https://github.com/jmaslak/App-RouterColorizer
