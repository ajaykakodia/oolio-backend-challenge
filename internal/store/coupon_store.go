package store

import (
	"bufio"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	ErrCouponNotFound    = errors.New("coupon not found")
	ErrCouponInvalid     = errors.New("coupon is not valid")
	ErrCouponAlreadyUsed = errors.New("coupon has already been used")
)

const (
	minCouponLength = 8
	maxCouponLength = 10
	minFileCount    = 2
)

// CouponStore implements CouponStore using an in-memory map
type CouponStore struct {
	mu           sync.RWMutex
	validCoupons map[string]struct{}
}

// NewCouponStore creates a new CouponStore
func NewCouponStore() *CouponStore {
	return &CouponStore{
		validCoupons: make(map[string]struct{}),
	}
}

// LoadFromDirectory loads coupons from all files in the specified directory
// streams files and only keeps valid coupons
func (m *CouponStore) LoadFromDirectory(dirPath string) error {
	files, err := filepath.Glob(filepath.Join(dirPath, "*.txt"))
	if err != nil {
		return err
	}

	if len(files) < minFileCount {
		log.Printf("Warning: Found %d coupon files, need at least %d for valid coupons", len(files), minFileCount)
		return nil
	}

	log.Printf("Loading coupons from %d files...", len(files))

	// Phase 1: Count occurrences across files using a map
	couponFileMap := make(map[string]uint8)

	for fileIdx, filePath := range files {
		if err := m.processFile(filePath, fileIdx, couponFileMap); err != nil {
			log.Printf("Error processing file %s: %v", filePath, err)
			continue
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for code, fileMask := range couponFileMap {
		if countBits(fileMask) >= minFileCount {
			m.validCoupons[code] = struct{}{}
		}
	}

	log.Printf("Loaded %d valid coupons (appearing in %d+ files)", len(m.validCoupons), minFileCount)
	return nil
}

// processFile streams a file and updates the coupon-to-file mapping
func (m *CouponStore) processFile(filePath string, fileIdx int, couponFileMap map[string]uint8) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	// Increase buffer size for potentially long lines
	buf := make([]byte, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	lineCount := 0
	fileBit := uint8(1 << fileIdx)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lineCount++

		// Validate coupon length (8-10 characters)
		if len(line) >= minCouponLength && len(line) <= maxCouponLength {
			couponFileMap[line] |= fileBit
		}

		// Log progress every 10 million lines
		if lineCount%10000000 == 0 {
			log.Printf("Processed %d million lines from %s", lineCount/1000000, filepath.Base(filePath))
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	log.Printf("Finished processing %s: %d lines", filepath.Base(filePath), lineCount)
	return nil
}

// countBits counts the number of set bits in a byte
func countBits(n uint8) int {
	count := 0
	for n > 0 {
		count += int(n & 1)
		n >>= 1
	}
	return count
}

// ValidateCoupon checks if a coupon code is valid
func (m *CouponStore) ValidateCoupon(ctx context.Context, code string) (bool, error) {
	// First check length validation
	if len(code) < minCouponLength || len(code) > maxCouponLength {
		return false, nil
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	_, exists := m.validCoupons[code]
	return exists, nil
}

// ConsumeCoupon validates and consumes a coupon
func (m *CouponStore) ConsumeCoupon(ctx context.Context, code string) error {
	// First check length validation
	if len(code) < minCouponLength || len(code) > maxCouponLength {
		return ErrCouponInvalid
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.validCoupons[code]; !exists {
		return ErrCouponInvalid
	}

	return nil
}
