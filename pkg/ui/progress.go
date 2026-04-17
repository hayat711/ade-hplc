// Package ui provides user interface components for ADE
package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// ProgressBar represents a progress bar
type ProgressBar struct {
	total       int
	current     int
	width       int
	description string
	startTime   time.Time
	mu          sync.Mutex
	writer      io.Writer
}

// NewProgressBar creates a new progress bar
func NewProgressBar(total int, description string) *ProgressBar {
	return &ProgressBar{
		total:       total,
		current:     0,
		width:       50,
		description: description,
		startTime:   time.Now(),
		writer:      os.Stdout,
	}
}

// SetWriter sets the output writer
func (pb *ProgressBar) SetWriter(w io.Writer) {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	pb.writer = w
}

// Add increments the progress by n
func (pb *ProgressBar) Add(n int) {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	
	pb.current += n
	if pb.current > pb.total {
		pb.current = pb.total
	}
	
	pb.render()
}

// Set sets the current progress
func (pb *ProgressBar) Set(n int) {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	
	pb.current = n
	if pb.current > pb.total {
		pb.current = pb.total
	}
	
	pb.render()
}

// Finish completes the progress bar
func (pb *ProgressBar) Finish() {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	
	pb.current = pb.total
	pb.render()
	fmt.Fprintln(pb.writer)
}

// render draws the progress bar (must be called with lock held)
func (pb *ProgressBar) render() {
	if pb.total == 0 {
		return
	}
	
	percentage := float64(pb.current) / float64(pb.total) * 100
	filled := int(float64(pb.width) * float64(pb.current) / float64(pb.total))
	
	// Build progress bar
	bar := strings.Repeat("=", filled)
	if filled < pb.width {
		bar += ">"
		bar += strings.Repeat(" ", pb.width-filled-1)
	}
	
	// Calculate ETA
	elapsed := time.Since(pb.startTime)
	var eta string
	if pb.current > 0 {
		avgTimePerItem := elapsed / time.Duration(pb.current)
		remaining := time.Duration(pb.total-pb.current) * avgTimePerItem
		eta = formatDuration(remaining)
	} else {
		eta = "calculating..."
	}
	
	// Calculate rate
	rate := float64(pb.current) / elapsed.Seconds()
	
	// Print progress bar
	fmt.Fprintf(pb.writer, "\r%s [%s] %d/%d (%.1f%%) | %.1f it/s | ETA: %s",
		pb.description, bar, pb.current, pb.total, percentage, rate, eta)
}

// GetCurrent returns the current progress
func (pb *ProgressBar) GetCurrent() int {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	return pb.current
}

// GetTotal returns the total items
func (pb *ProgressBar) GetTotal() int {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	return pb.total
}

// SimpleProgress provides a simple progress indicator without a bar
type SimpleProgress struct {
	description string
	current     int
	mu          sync.Mutex
	writer      io.Writer
}

// NewSimpleProgress creates a simple progress indicator
func NewSimpleProgress(description string) *SimpleProgress {
	return &SimpleProgress{
		description: description,
		writer:      os.Stdout,
	}
}

// Increment increments the counter
func (sp *SimpleProgress) Increment() {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	
	sp.current++
	fmt.Fprintf(sp.writer, "\r%s: %d", sp.description, sp.current)
}

// Finish completes the progress
func (sp *SimpleProgress) Finish() {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	
	fmt.Fprintf(sp.writer, "\r%s: %d - Complete\n", sp.description, sp.current)
}

// Spinner represents a loading spinner
type Spinner struct {
	message   string
	frames    []string
	current   int
	active    bool
	mu        sync.Mutex
	writer    io.Writer
	done      chan bool
}

// NewSpinner creates a new spinner
func NewSpinner(message string) *Spinner {
	return &Spinner{
		message: message,
		frames:  []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		writer:  os.Stdout,
		done:    make(chan bool),
	}
}

// Start starts the spinner animation
func (s *Spinner) Start() {
	s.mu.Lock()
	if s.active {
		s.mu.Unlock()
		return
	}
	s.active = true
	s.mu.Unlock()
	
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		
		for {
			select {
			case <-s.done:
				return
			case <-ticker.C:
				s.mu.Lock()
				fmt.Fprintf(s.writer, "\r%s %s", s.frames[s.current], s.message)
				s.current = (s.current + 1) % len(s.frames)
				s.mu.Unlock()
			}
		}
	}()
}

// Stop stops the spinner
func (s *Spinner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if !s.active {
		return
	}
	
	s.active = false
	s.done <- true
	fmt.Fprintf(s.writer, "\r%s\n", strings.Repeat(" ", len(s.message)+5))
}

// UpdateMessage updates the spinner message
func (s *Spinner) UpdateMessage(message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.message = message
}

// formatDuration formats a duration in human-readable form
func formatDuration(d time.Duration) string {
	if d < time.Second {
		return "< 1s"
	}
	
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60
	
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}