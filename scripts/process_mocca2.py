#!/usr/bin/env python3
"""
MOCCA2 Interface for ADE Extracted Data
Processes ADE JSON output with MOCCA2 for automated peak analysis
"""

import json
import numpy as np
from pathlib import Path
from typing import List, Dict
import argparse

try:
    from mocca2 import Chromatogram
    from matplotlib import pyplot as plt
except ImportError:
    print("Error: MOCCA2 not installed. Install with: pip install mocca2")
    exit(1)


class ADEtoMOCCA2:
    """Convert ADE extracted data to MOCCA2 chromatograms"""
    
    def __init__(self, ade_json_path: str):
        """Load ADE JSON output"""
        with open(ade_json_path, 'r') as f:
            self.data = json.load(f)
        
        self.name = Path(ade_json_path).stem
        
    def to_chromatogram(self) -> Chromatogram:
        """Convert to MOCCA2 Chromatogram object"""
        
        # Extract time and intensity arrays
        times = np.array([point[0] for point in self.data['x']['data']])
        intensities = np.array([point[1] for point in self.data['x']['data']])
        
        # Create 2D data array (wavelength × time)
        # Since we have single wavelength data, create shape (1, n_points)
        data_2d = intensities.reshape(1, -1)
        
        # Extract wavelength from signal name (e.g., "DAD1A,Sig=230,4  Ref=off")
        signal = self.data['x']['signal']
        wavelength = self._extract_wavelength(signal)
        
        # Create chromatogram
        chrom = Chromatogram(
            data=data_2d,
            wavelengths=np.array([wavelength]),
            xlabels=times,
            name=self.data['x']['name'],
            x_units='min',
            y_units=self.data['x']['unit']
        )
        
        # Add metadata
        chrom.metadata = {
            'date': self.data['x']['date'],
            'method': self.data['x']['method'],
            'signal': self.data['x']['signal'],
            'ade_peaks': self.data['y']  # Store original peak info
        }
        
        return chrom
    
    def _extract_wavelength(self, signal_str: str) -> float:
        """Extract wavelength from signal string"""
        # Parse "DAD1A,Sig=230,4  Ref=off" -> 230
        try:
            parts = signal_str.split('=')
            if len(parts) > 1:
                wl = parts[1].split(',')[0]
                return float(wl)
        except:
            pass
        
        return 230.0  # Default wavelength
    
    def get_ade_peaks(self) -> List[Dict]:
        """Get peak ranges extracted by ADE"""
        return self.data['y']


def process_ade_directory(input_dir: str, output_dir: str = None):
    """Process all ADE JSON files in a directory with MOCCA2"""
    
    input_path = Path(input_dir)
    if output_dir:
        output_path = Path(output_dir)
        output_path.mkdir(parents=True, exist_ok=True)
    else:
        output_path = input_path / "mocca2_results"
        output_path.mkdir(exist_ok=True)
    
    json_files = list(input_path.glob("*.json"))
    
    if not json_files:
        print(f"No JSON files found in {input_dir}")
        return
    
    print(f"Found {len(json_files)} chromatograms to process")
    
    for json_file in json_files:
        print(f"\nProcessing: {json_file.name}")
        
        try:
            # Load ADE data
            converter = ADEtoMOCCA2(str(json_file))
            chrom = converter.to_chromatogram()
            
            # Process with MOCCA2
            print("  - Correcting baseline...")
            chrom.correct_baseline()
            
            # Crop to region of interest (skip first/last minute)
            time_range = (1.0, chrom.xlabels[-1] - 1.0)
            print(f"  - Cropping to {time_range[0]:.1f} - {time_range[1]:.1f} min")
            chrom.extract_time(time_range[0], time_range[1], inplace=True)
            
            # Find peaks
            print("  - Finding peaks...")
            chrom.find_peaks(min_height=10)
            
            print(f"  - Found {len(chrom.peaks)} peaks")
            
            # Deconvolve peaks if overlapping
            if len(chrom.peaks) > 0:
                print("  - Deconvolving peaks...")
                chrom.deconvolve_peaks(
                    model="FraserSuzuki",
                    min_r2=0.995,
                    relaxe_concs=False,
                    max_comps=5
                )
            
            # Save results
            output_file = output_path / f"{json_file.stem}_mocca2.png"
            print(f"  - Saving plot to {output_file.name}")
            
            fig = chrom.plot()
            plt.savefig(output_file, dpi=300, bbox_inches='tight')
            plt.close(fig)
            
            # Save peak table
            if hasattr(chrom, 'peak_table') and chrom.peak_table is not None:
                csv_file = output_path / f"{json_file.stem}_peaks.csv"
                chrom.peak_table.to_csv(csv_file, index=False)
                print(f"  - Saved peak table to {csv_file.name}")
            
            # Compare with ADE peaks
            ade_peaks = converter.get_ade_peaks()
            print(f"\n  Comparison:")
            print(f"    ADE detected peaks: {len(ade_peaks)}")
            print(f"    MOCCA2 detected peaks: {len(chrom.peaks)}")
            
            if ade_peaks:
                print(f"\n  ADE Peak Ranges (min):")
                for i, peak in enumerate(ade_peaks, 1):
                    print(f"    Peak {i}: {peak['begin_time']:.2f} - {peak['end_time']:.2f}")
            
            print(f"  ✓ Successfully processed {json_file.name}")
            
        except Exception as e:
            print(f"  ✗ Error processing {json_file.name}: {e}")
            continue
    
    print(f"\n✓ Processing complete. Results saved to {output_path}")


def process_single_file(json_path: str, show_plot: bool = True):
    """Process a single ADE JSON file"""
    
    print(f"Loading: {json_path}")
    
    # Convert to MOCCA2 format
    converter = ADEtoMOCCA2(json_path)
    chrom = converter.to_chromatogram()
    
    print(f"Sample: {chrom.name}")
    print(f"Data points: {len(chrom.xlabels)}")
    print(f"Time range: {chrom.xlabels[0]:.2f} - {chrom.xlabels[-1]:.2f} min")
    
    # Process
    print("\nProcessing chromatogram...")
    chrom.correct_baseline()
    chrom.extract_time(1.0, chrom.xlabels[-1] - 1.0, inplace=True)
    chrom.find_peaks(min_height=10)
    
    print(f"Found {len(chrom.peaks)} peaks")
    
    if len(chrom.peaks) > 0:
        print("Deconvolving peaks...")
        chrom.deconvolve_peaks(
            model="FraserSuzuki",
            min_r2=0.995,
            relaxe_concs=False,
            max_comps=5
        )
    
    # Compare with ADE peaks
    ade_peaks = converter.get_ade_peaks()
    print(f"\nComparison:")
    print(f"  ADE peaks: {len(ade_peaks)}")
    print(f"  MOCCA2 peaks: {len(chrom.peaks)}")
    
    if ade_peaks:
        print(f"\nADE Peak Ranges:")
        for i, peak in enumerate(ade_peaks, 1):
            print(f"  {i}. {peak['begin_time']:.2f} - {peak['end_time']:.2f} min")
    
    # Plot
    chrom.plot()
    
    if show_plot:
        plt.show()
    else:
        output_file = Path(json_path).with_suffix('.png')
        plt.savefig(output_file, dpi=300, bbox_inches='tight')
        print(f"\nPlot saved to: {output_file}")
        plt.close()
    
    return chrom


if __name__ == "__main__":
    parser = argparse.ArgumentParser(
        description="Process ADE extracted chromatograms with MOCCA2"
    )
    
    parser.add_argument(
        'input',
        help='Input JSON file or directory containing JSON files'
    )
    
    parser.add_argument(
        '-o', '--output',
        help='Output directory for results',
        default=None
    )
    
    parser.add_argument(
        '--batch',
        action='store_true',
        help='Process all files in directory (batch mode)'
    )
    
    parser.add_argument(
        '--no-plot',
        action='store_true',
        help='Don\'t show interactive plot (save to file instead)'
    )
    
    args = parser.parse_args()
    
    input_path = Path(args.input)
    
    if args.batch or input_path.is_dir():
        process_ade_directory(str(input_path), args.output)
    else:
        process_single_file(str(input_path), show_plot=not args.no_plot)