# Speedy Git Automator

Speedy Git Automator is a command-line tool written in Go that simplifies common Git workflows. It helps you manage your Git repositories by providing an interactive interface to check status, stage changes, commit, push, pull, and more.

## Features

- **Interactive Git Status**: Get a clear overview of your repository's status, including current branch, ahead/behind status, modified, untracked, and staged files.
- **Conflict Detection**: Automatically detects merge conflicts and alerts you.
- **Simplified Workflow**: Guides you through common Git operations with easy-to-use prompts.
- **Go-based**: Built with Go for fast performance and cross-platform compatibility.

## Installation

To install Speedy Git Automator, follow these steps:

1.  **Prerequisites**:
    *   Go (version 1.16 or higher) installed on your system.
    *   Git installed and configured on your system.

2.  **Clone the repository**:
    ```bash
    git clone https://github.com/dev-infinity101/speedy-git-automator.git
    ```


3.  **Build the executable**:
    ```bash
    go build main.go
    ```
    This will create an executable file named `main.exe` (or `main` on Linux/macOS) in the current directory.

4.  **(Optional) Add to PATH**:
    To run the automator from any directory, add the directory containing the executable to your system's PATH environment variable.

## Usage

Navigate to your Git repository in the terminal and run the executable:

```bash
./main
```

The automator will display your current Git status and present you with a menu of actions you can perform.

## Contributing

Contributions are welcome! If you have suggestions for improvements or new features, please open an issue or submit a pull request.