# Changelog

All notable changes to this project are listed here, in the form of [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [Semantic Versioning](https://semver.org/). Each line names its commits.

## [Unreleased]

### Added

- `Mutable.WriteTo` and `ReadMutable` save a `Mutable` with its rows and every slot's state under a CRC-32, and load it back (D025; 7b8d846).
- Fuzz targets for `Read`, `View` and `ReadMutable`, which `go test` runs on their seed files; README's example saves with `WriteAligned` and loads with `View`, which checks the rows.
