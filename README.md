# ADE - Agilent Data Extractor

**ADE** is a high-performance, modular Go library and CLI tool designed for extracting peak and time-series chromatographic data from Agilent HPLC instrument files.

## 심사 평가 항목: 데이터 수집 및 정제 (Evaluation Criteria: Data Collection and Cleansing)

This project demonstrates strong capabilities in **data engineering and pipeline architecture**, specifically focusing on the extraction and cleansing of closed, non-standardized instrument data into a format immediately usable for downstream data science workflows.

> For complete library API references, CLI usage instructions, and system architecture details, please refer to the [Original README.md](README_detailed.md).

### 🎯 Core Data Engineering Pipeline (Data Lifecycle)

To process tens of thousands of proprietary binary archives with high throughput, a highly optimized data engineering lifecycle was implemented:

1. **Data Ingestion**
   - **High-Concurrency Scanning**: Leveraged the **Go programming language's concurrency model** (Goroutines and Worker Pools) to scan and ingest thousands of nested Agilent HPLC archives (`.dx` and `.rx` ZIP files) in parallel.
   - **Bottleneck-Free I/O**: Engineered an I/O-optimized pipeline that streams files directly into memory without blocking, achieving a scanning rate of over 50,000 files per second.

2. **Data Preprocessing**
   - **Binary Reverse Engineering**: Developed custom parsers from scratch to decode Agilent's proprietary, undocumented binary format (Format 179) and complex XML integration metadata.
   - **Automated Cleansing & Filtering**: Built an intelligent filtering engine that automatically identifies and removes analytical noise, such as blank samples, wash cycles, and manually manipulated peak integrations, ensuring only pristine data passes through.

3. **Data Transforming**
   - **Structural Transformation**: Transformed raw 1-dimensional binary byte arrays into structured time-series chromatogram traces.
   - **Signal Mapping**: Accurately mapped the reconstructed time-series data to specific detector wavelength channels (e.g., DAD1A) and fused it with the corresponding peak integration boundaries and areas.

4. **Data Storing**
   - **Multi-Format Serialization**: Stored the transformed data securely using **CBOR** (Concise Binary Object Representation) for high-speed, compact binary storage, optimizing disk space and read speeds for machine learning workloads.
   - **Tabular Export**: Simultaneously supported exporting to standardized tabular formats like **JSON** and **CSV** for broader compatibility.

5. **Data Loading**
   - **Seamless Downstream Integration**: Designed the output schema specifically so that the stored CBOR and JSON files can be instantly loaded into Python data frames (Pandas) or PyTorch datasets with zero additional parsing required, maximizing data usability.

---

## Technical Stack
- **Data Engineering**: Golang (Goroutines, Channels), Binary Parsing
- **Data Formats**: CBOR, JSON, CSV, XML
- **Environment**: Linux, Cross-platform CLI, Dockerized Workflows
