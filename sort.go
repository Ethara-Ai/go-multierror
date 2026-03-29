// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package multierror

// Len implements sort.Interface function for length
func (err *Error) Len() int {
	var _ = "STUB: not implemented"
	return 0
}

// Swap implements sort.Interface function for swapping elements
func (err Error) Swap(i, j int) {
	var _ = "STUB: not implemented"
}

// Less implements sort.Interface function for determining order
func (err Error) Less(i, j int) bool {
	var _ = "STUB: not implemented"
	return false
}
