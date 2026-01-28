package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCouponStore_ValidateCoupon(t *testing.T) {
	store := NewCouponStore()
	ctx := context.Background()

	// Manually add some valid coupons for testing
	store.validCoupons["HAPPYHRS"] = struct{}{}
	store.validCoupons["FIFTYOFF"] = struct{}{}

	tests := []struct {
		name       string
		couponCode string
		wantValid  bool
	}{
		{
			name:       "Valid coupon - HAPPYHRS",
			couponCode: "HAPPYHRS",
			wantValid:  true,
		},
		{
			name:       "Valid coupon - FIFTYOFF",
			couponCode: "FIFTYOFF",
			wantValid:  true,
		},
		{
			name:       "Invalid coupon - not in store",
			couponCode: "INVALID",
			wantValid:  false,
		},
		{
			name:       "Invalid coupon - too short",
			couponCode: "SHORT",
			wantValid:  false,
		},
		{
			name:       "Invalid coupon - too long",
			couponCode: "TOOLONGCODE",
			wantValid:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := store.ValidateCoupon(ctx, tt.couponCode)
			if err != nil {
				t.Errorf("ValidateCoupon() error = %v", err)
				return
			}
			if valid != tt.wantValid {
				t.Errorf("ValidateCoupon() = %v, want %v", valid, tt.wantValid)
			}
		})
	}
}

func TestCouponStore_ConsumeCoupon(t *testing.T) {
	store := NewCouponStore()
	ctx := context.Background()

	// Add valid coupons
	store.validCoupons["HAPPYHRS"] = struct{}{}
	store.validCoupons["ONETIME"] = struct{}{}

	tests := []struct {
		name       string
		couponCode string
		wantErr    bool
		errType    error
	}{
		{
			name:       "Consume valid coupon",
			couponCode: "HAPPYHRS",
			wantErr:    false,
		},
		{
			name:       "Consume invalid coupon",
			couponCode: "INVALID",
			wantErr:    true,
			errType:    ErrCouponInvalid,
		},
		{
			name:       "Consume too short coupon",
			couponCode: "SHORT",
			wantErr:    true,
			errType:    ErrCouponInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.ConsumeCoupon(ctx, tt.couponCode)
			if (err != nil) != tt.wantErr {
				t.Errorf("ConsumeCoupon() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != tt.errType {
				t.Errorf("ConsumeCoupon() error = %v, want %v", err, tt.errType)
			}
		})
	}
}

func TestCouponStore_LoadFromDirectory(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()

	// Create test files with coupons
	testCoupons := map[string][]string{
		"couponbase1.txt": {
			"HAPPYHRS",  // Valid: 8 chars, will be in 2 files
			"FIFTYOFF",  // Valid: 8 chars, will be in 2 files
			"SHORT",     // Invalid: too short
			"SUPER100",  // 8 chars, but will only be in 1 file
			"TESTCODE1", // Valid: 9 chars, will be in 2 files
		},
		"couponbase2.txt": {
			"HAPPYHRS",    // Duplicate from file1
			"FIFTYOFF",    // Duplicate from file1
			"TOOLONGCODE", // Invalid: too long
			"NEWCODE99",   // Valid: 9 chars, will only be in 1 file
			"TESTCODE1",   // Duplicate from file1
		},
		"couponbase3.txt": {
			"DIFFERENT", // Valid: 9 chars, but only in 1 file
		},
	}

	// Write test files
	for filename, coupons := range testCoupons {
		content := ""
		for _, coupon := range coupons {
			content += coupon + "\n"
		}
		err := os.WriteFile(filepath.Join(tmpDir, filename), []byte(content), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	// Load coupons
	store := NewCouponStore()
	err := store.LoadFromDirectory(tmpDir)
	if err != nil {
		t.Errorf("LoadFromDirectory() error = %v", err)
	}

	// Verify valid coupons (appearing in 2+ files)
	expectedValid := []string{"HAPPYHRS", "FIFTYOFF", "TESTCODE1"}
	for _, code := range expectedValid {
		if _, exists := store.validCoupons[code]; !exists {
			t.Errorf("Expected coupon %s to be valid", code)
		}
	}

	// Verify invalid coupons are not loaded
	expectedInvalid := []string{"SHORT", "SUPER100", "TOOLONGCODE", "NEWCODE99", "DIFFERENT"}
	for _, code := range expectedInvalid {
		if _, exists := store.validCoupons[code]; exists {
			t.Errorf("Expected coupon %s to be invalid", code)
		}
	}

	// Check total count
	expectedCount := len(expectedValid)
	actualCount := len(store.validCoupons)
	if actualCount != expectedCount {
		t.Errorf("Expected %d valid coupons, got %d", expectedCount, actualCount)
	}
}
