# ADE - Agilent Data Extractor

ADE is a high-performance Go library and CLI tool for extracting chromatographic peak and time-series data from Agilent HPLC instrument files. It processes `.dx` (ACMD injection metadata with `.CH` binary channel data) and `.rx` (ACAML integration results) ZIP archives, matching file pairs to extract detector traces and associated peak integration information. The tool supports multiple output formats (CBOR, JSON, CSV, MOCCA2), concurrent processing via worker pools, and channel filtering for specific detector signals like DAD1A.
