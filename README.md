# Time-Lock for Windows

Time-Lock is a Golang-based Windows application that allows you to temporarily "lock" your folders for a specific duration of time. By seamlessly integrating into your Windows File Explorer right-click context menu, securing a folder is just a click away.

You must set a master password to override the timer in case of an emergency. The application is entirely resilient against system restarts—meaning your folders will securely unlock themselves in the background once the time expires, even if your computer was turned off!

## Features
- **Context-Menu Integration:** "Time-Lock" option organically appears when you right-click any folder in Windows Explorer.
- **Background Auto-Unlock:** Runs silently in the background and registers to Windows Startup so active time-locks persist flawlessly across computer reboots.
- **Native GUI:** Built with the Fyne UI framework for a sleek locking and unlocking UI experience.
- **Secure System-level Locks:** Leverages built-in Windows `icacls` to deny user-group Read/Write/Execute permissions. This safely protects your files without needing any sluggish full-directory encryption processes.

## Prerequisites
- **Windows OS** (Tested on Windows 10/11)
- **Go** (1.18+ recommended)
- **C Compiler** (Like [MinGW-w64](https://www.mingw-w64.org/)) strictly required by the Fyne UI framework for rendering graphical components.

## Installation & Setup

1. **Download the Source Code**
2. **Build the Application**
   Open PowerShell or Command Prompt in the project directory and run:
   ```ps1
   # (Optional) If you have a 32-bit GCC compiler, force the Go Arch: $env:GOARCH="386"
   $env:CGO_ENABLED="1"
   go build -ldflags "-s -w -H=windowsgui" -o timelock.exe
   ```
3. **Install the Windows Bindings**
   Run the newly built executable with the `--install` flag to automatically register the context-menu and startup scripts into your system's registry:
   ```ps1
   .\timelock.exe --install
   ```

## Usage

1. **Locking a Folder:**
   - Open File Explorer.
   - Right-click any folder (click "Show more options" if on Windows 11).
   - Select **"Time-Lock"**.
   - Input your desired locking duration (in minutes) and your emergency override master password.
   - Click **Lock Folder**. The folder will immediately become inaccessible with an "Access Denied" error if opened.

2. **Manually Unlocking a Folder (Override):**
   - Right-click the locked folder and select **"Time-Lock"** again.
   - The application will dynamically recognize the active lock on that directory and prompt you for the master password.
   - Enter your password to instantly regain access.

3. **Automatic Unlocking:**
   - If you bypass the manual unlock, the background daemon will continuously monitor the timer. Once your specified time duration expires, the folder will transparently and automatically authorize your permissions and un-lock itself.

## Uninstallation
To cleanly remove the "Time-Lock" option from your context menu and startup folder, simply run:
```ps1
.\timelock.exe --uninstall
```
