### Responsibilities of Each Package
- Package	Responsibility
- app	    Managing the application-wide state
- editor	The core text-editing engine
- workspace	Managing open files and tabs
- explorer	Managing directory navigation
- keymap	Defining and detecting keyboard bindings
- commands	Executing application actions
- storage	Reading and writing files
- config	Settings and themes
- ui	    Displaying and laying out components

### Key	Action	Behavior
- Ctrl+S	Save the active file
- Ctrl+X	Save All & Exit	Save all modified files and exit, Fail-safe
- Ctrl+D	Discard & Exit ,Exit without saving, Confirmation Dialog
- Ctrl+F	Safe Exit ,Exit only if no files have been modified
- Ctrl+G	Go To Line Go to a specific line
- Ctrl+E	Line End ,End of the line
- Ctrl+Q	Line Start Beginning of the line
- Ctrl+←	Previous Tab Previous file
- Ctrl+→	Next Tab Next file

### Write Behavior
Atomic Write:
- Write on a TEMP File and Rename it after successful save
- Stops The breaking of the original file, slows the save action with big files, eats more memory

### Theme Manager
Address: ~/.config/nevis/config.json
Example: { theme: dark }

### FSNotify
Alert if the file is changed by outside

### Chroma/v2
Syntax Highlighting