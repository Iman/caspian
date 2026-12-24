<div dir="ltr">

[English](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance) | [فارسی](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.fa) | [Русский](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ru) | [中文](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.zh) | [العربية](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ar) | [Türkçe](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.tr) | [اردو](https://github.com/Iman/caspian/wiki/Releases-and-Maintenance.ur)

</div>

# Releases and maintenance



[Caspian wiki](https://github.com/Iman/caspian/wiki/Home)

Use the installation guide for download verification, updates, and available removal procedures. Packaging and release automation remain in the repository.

Version v0.3.1: on Windows, Caspian turns the hotspot off before it removes its firewall rules, and records for a network adapter that no longer exists clear themselves. Windows Setup can install without questions, and Caspian Control then offers to make a panel password. Every package has the licence texts of all included components, and on Linux `caspian licenses` prints them.

Version v0.3.0 adds twelve connection methods: WireGuard, AmneziaWG, TUIC v5, AnyTLS, NaiveProxy, ShadowTLS, Mieru, Juicity, Hysteria 1, ShadowsocksR, Tor with bridges and a DNS tunnel. It also reads sing-box JSON and SIP008.

Version v0.2.14 limits retries for tunnel test port collisions to five attempts. It adds regression tests and updates the main CI actions to Node.js 24. [Pull request #12](https://github.com/Iman/caspian/pull/12) contains these changes.

Each version tag starts the release workflow. The workflow runs the build gate, then builds Linux binaries and Windows and macOS installers. It saves these files and `SHA256SUMS` in an Actions artifact named `release-<tag>`.

The maintainer downloads the artifact and verifies its checksums and version. The maintainer uses their GitHub account to upload all files to a draft release, then publishes it. GitHub locks the tag and asset files after publication.

Tags with a suffix, such as `v1.2.3-rc.1`, require a prerelease. A prerelease must not replace the latest stable release.



- [release.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/release.yml)
- [package.yml](https://github.com/Iman/caspian/blob/main/.github/workflows/package.yml)



<!-- Caspian guide navigation -->

Caspian guides: [setup and supported protocols](https://github.com/Iman/caspian/wiki/Home) · [SNI spoofing for DPI circumvention: setup and limits](https://github.com/Iman/caspian/wiki/SNI-Spoofing).
