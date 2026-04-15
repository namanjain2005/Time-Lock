//go:build windows

package core

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// LockFolder adds a DENY ACE for the current user on the folder,
// blocking all access (equivalent to: icacls folder /deny USER:(OI)(CI)(F)).
func LockFolder(folderPath string) error {
	user := os.Getenv("USERNAME")
	if user == "" {
		return fmt.Errorf("USERNAME environment variable not found")
	}

	pathW, err := syscall.UTF16PtrFromString(folderPath)
	if err != nil {
		return fmt.Errorf("invalid folder path: %v", err)
	}
	userW, err := syscall.UTF16PtrFromString(user)
	if err != nil {
		return fmt.Errorf("invalid username: %v", err)
	}

	// 1. Retrieve the current DACL
	var pOldDacl uintptr
	var pSecDesc uintptr
	ret, _, _ := procGetNamedSecurityInfoW.Call(
		uintptr(unsafe.Pointer(pathW)),
		SE_FILE_OBJECT,
		DACL_SECURITY_INFORMATION,
		0, 0,
		uintptr(unsafe.Pointer(&pOldDacl)),
		0,
		uintptr(unsafe.Pointer(&pSecDesc)),
	)
	if ret != 0 {
		return fmt.Errorf("GetNamedSecurityInfoW failed with code %d", ret)
	}
	defer procLocalFree.Call(pSecDesc)

	// 2. Build an EXPLICIT_ACCESS entry that denies everything
	ea := EXPLICIT_ACCESS_W{
		AccessPermissions: GENERIC_ALL,
		AccessMode:        DENY_ACCESS,
		Inheritance:       OBJECT_INHERIT_ACE | CONTAINER_INHERIT_ACE,
		Trustee: TRUSTEE_W{
			MultipleTrusteeOperation: NO_MULTIPLE_TRUSTEE,
			MultipleTrustee:          nil,
			TrusteeForm:             TRUSTEE_IS_NAME,
			TrusteeType:             TRUSTEE_IS_USER,
			TrusteeName:             userW,
		},
	}

	// 3. Merge the new entry into the existing DACL
	var pNewDacl uintptr
	ret, _, _ = procSetEntriesInAclW.Call(
		1,
		uintptr(unsafe.Pointer(&ea)),
		pOldDacl,
		uintptr(unsafe.Pointer(&pNewDacl)),
	)
	if ret != 0 {
		return fmt.Errorf("SetEntriesInAclW failed with code %d", ret)
	}
	defer procLocalFree.Call(pNewDacl)

	// 4. Apply the new DACL to the folder
	ret, _, _ = procSetNamedSecurityInfoW.Call(
		uintptr(unsafe.Pointer(pathW)),
		SE_FILE_OBJECT,
		DACL_SECURITY_INFORMATION,
		0, 0,
		pNewDacl,
		0,
	)
	if ret != 0 {
		return fmt.Errorf("SetNamedSecurityInfoW failed with code %d", ret)
	}
	return nil
}

// UnlockFolder removes all explicit ACEs for the current user,
// restoring inherited permissions (equivalent to: icacls folder /remove:d USER).
func UnlockFolder(folderPath string) error {
	user := os.Getenv("USERNAME")
	if user == "" {
		return fmt.Errorf("USERNAME environment variable not found")
	}

	pathW, err := syscall.UTF16PtrFromString(folderPath)
	if err != nil {
		return fmt.Errorf("invalid folder path: %v", err)
	}
	userW, err := syscall.UTF16PtrFromString(user)
	if err != nil {
		return fmt.Errorf("invalid username: %v", err)
	}

	// 1. Retrieve the current DACL
	var pOldDacl uintptr
	var pSecDesc uintptr
	ret, _, _ := procGetNamedSecurityInfoW.Call(
		uintptr(unsafe.Pointer(pathW)),
		SE_FILE_OBJECT,
		DACL_SECURITY_INFORMATION,
		0, 0,
		uintptr(unsafe.Pointer(&pOldDacl)),
		0,
		uintptr(unsafe.Pointer(&pSecDesc)),
	)
	if ret != 0 {
		return fmt.Errorf("GetNamedSecurityInfoW failed with code %d", ret)
	}
	defer procLocalFree.Call(pSecDesc)

	// 2. REVOKE_ACCESS removes all explicit entries for the trustee
	//    (the deny ACE we added), while keeping inherited ACEs intact.
	ea := EXPLICIT_ACCESS_W{
		AccessPermissions: 0,
		AccessMode:        REVOKE_ACCESS,
		Inheritance:       0,
		Trustee: TRUSTEE_W{
			MultipleTrusteeOperation: NO_MULTIPLE_TRUSTEE,
			MultipleTrustee:          nil,
			TrusteeForm:             TRUSTEE_IS_NAME,
			TrusteeType:             TRUSTEE_IS_USER,
			TrusteeName:             userW,
		},
	}

	var pNewDacl uintptr
	ret, _, _ = procSetEntriesInAclW.Call(
		1,
		uintptr(unsafe.Pointer(&ea)),
		pOldDacl,
		uintptr(unsafe.Pointer(&pNewDacl)),
	)
	if ret != 0 {
		return fmt.Errorf("SetEntriesInAclW (REVOKE) failed with code %d", ret)
	}
	defer procLocalFree.Call(pNewDacl)

	// 3. Apply the cleaned DACL
	ret, _, _ = procSetNamedSecurityInfoW.Call(
		uintptr(unsafe.Pointer(pathW)),
		SE_FILE_OBJECT,
		DACL_SECURITY_INFORMATION,
		0, 0,
		pNewDacl,
		0,
	)
	if ret != 0 {
		return fmt.Errorf("SetNamedSecurityInfoW failed with code %d", ret)
	}
	return nil
}
