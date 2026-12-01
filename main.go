package main

import (
    _ "embed"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "time"

    "github.com/go-gui-org/go-gui/gui"
    "github.com/go-gui-org/go-gui/gui/backend"
)

//go:embed winres/app.png
var embeddedIconPNG []byte

type App struct {
    IsRunning      bool
    LastOperation  string
    LastOpTime     string
    MongoDBPath    string
    MongoDBVersion string
    Port           string
    Process        *exec.Cmd
}

func main() {
    app := &App{
        IsRunning:      false,
        LastOperation:  "Service initialized.",
        LastOpTime:     time.Now().Format("02/01/2006 15:04:05"),
        Port:           "27017",
        MongoDBVersion: "Unknown",
    }

    // Find MongoDB in bin folder
    app.findMongoDBPath()
    
    // Get MongoDB version
    app.getMongoDBVersion()

    // Load icon
    icon := loadIcon()

    w := gui.NewWindow(gui.WindowCfg{
        Title:   "MongoDB Service Manager",
        Width:   520,
        Height:  450,
        State:   app,
        IconPNG: icon,
        OnInit: func(w *gui.Window) {
            w.SetView(mainView)
            w.Maximize()
        },
    })

    backend.Run(w)
}

func loadIcon() []byte {
    // Try to load PNG icon from current or executable directory
    exePath, _ := os.Executable()
    exeDir := filepath.Dir(exePath)

    iconPaths := []string{
        filepath.Join(exeDir, "app.png"),
        filepath.Join(exeDir, "winres", "app.png"),
        "app.png",
        filepath.Join("winres", "app.png"),
    }

    for _, iconPath := range iconPaths {
        if data, err := os.ReadFile(iconPath); err == nil {
            return data
        }
    }

    // Fallback to embedded icon
    return embeddedIconPNG
}

func mainView(w *gui.Window) gui.View {
    app := gui.State[App](w)

    return gui.Column(gui.ContainerCfg{
        Sizing:  gui.FillFill,
        Padding: gui.PadAll(12),
        Spacing: gui.SpacingPx(10),
        Content: []gui.View{
            headerSection(app),
            serviceInfoPanel(app),
            actionButtons(w, app),
            lastOperationPanel(app),
        },
    })
}

func headerSection(app *App) gui.View {
    return gui.Column(gui.ContainerCfg{
        HAlign: gui.HAlignCenter,
        Sizing: gui.FillFit,
        Spacing: gui.SpacingPx(6),
        Content: []gui.View{
            gui.Row(gui.ContainerCfg{
                VAlign:  gui.VAlignMiddle,
                HAlign:  gui.HAlignCenter,
                Spacing: gui.SpacingPx(10),
                Content: []gui.View{
                    gui.Canvas(gui.ContainerCfg{
                        Width:  40,
                        Height: 40,
                        Color:  gui.RGB(0x47, 0xA2, 0x48),
                        Radius: gui.RadiusPx(5),
                    }),
                    gui.Column(gui.ContainerCfg{
                        Content: []gui.View{
                            gui.Label("MongoDB", gui.TextStyle{
                                Size: 22,
                            }),
                            gui.Label("Database Service", gui.TextStyle{
                                Size:  12,
                                Color: gui.RGB(0x60, 0x60, 0x60),
                            }),
                        },
                    }),
                },
            }),
            statusBadge(app.IsRunning),
        },
    })
}

func statusBadge(isRunning bool) gui.View {
    bgColor := gui.RGBA(0x47, 0xA2, 0x48, 0x30)
    textColor := gui.RGB(0x0A, 0x66, 0x0A)
    statusText := "RUNNING"

    if !isRunning {
        bgColor = gui.RGBA(0xDC, 0x35, 0x45, 0x30)
        textColor = gui.RGB(0xDC, 0x35, 0x45)
        statusText = "STOPPED"
    }

    return gui.Canvas(gui.ContainerCfg{
        Color:   bgColor,
        Radius:  gui.RadiusPx(12),
        Padding: gui.NewPadding(6, 16, 6, 16),
        Content: []gui.View{
            gui.Row(gui.ContainerCfg{
                VAlign:  gui.VAlignMiddle,
                Spacing: gui.SpacingPx(5),
                Content: []gui.View{
                    gui.Circle(gui.ContainerCfg{
                        Width:  8,
                        Height: 8,
                        Color:  textColor,
                    }),
                    gui.Label(statusText, gui.TextStyle{
                        Size:  12,
                        Color: textColor,
                    }),
                },
            }),
        },
    })
}

func serviceInfoPanel(app *App) gui.View {
    statusText := "Running"
    statusColor := gui.RGB(0x0A, 0x66, 0x0A)
    statusBg := gui.RGBA(0x47, 0xA2, 0x48, 0x30)
    
    if !app.IsRunning {
        statusText = "Stopped"
        statusColor = gui.RGB(0xDC, 0x35, 0x45)
        statusBg = gui.RGBA(0xDC, 0x35, 0x45, 0x30)
    }

    return gui.Canvas(gui.ContainerCfg{
        Color:   gui.RGBA(0xE3, 0xF2, 0xFD, 0xFF),
        Radius:  gui.RadiusPx(6),
        Padding: gui.PadAll(12),
        Sizing:  gui.FillFit,
        Content: []gui.View{
            gui.Column(gui.ContainerCfg{
                Spacing: gui.SpacingPx(8),
                Sizing:  gui.FillFit,
                Content: []gui.View{
                    gui.Row(gui.ContainerCfg{
                        VAlign:  gui.VAlignMiddle,
                        Spacing: gui.SpacingPx(6),
                        Content: []gui.View{
                            gui.Circle(gui.ContainerCfg{
                                Width:  16,
                                Height: 16,
                                Color:  gui.RGB(0x21, 0x96, 0xF3),
                            }),
                            gui.Label("SERVICE INFORMATION", gui.TextStyle{
                                Size:  11,
                                Color: gui.RGB(0x21, 0x96, 0xF3),
                            }),
                        },
                    }),
                    
                    gui.Column(gui.ContainerCfg{
                        Spacing: gui.SpacingPx(6),
                        Content: []gui.View{
                            infoRow("Service Name", "MongoDB"),
                            infoRow("Default Port", app.Port),
                            
                            gui.Row(gui.ContainerCfg{
                                VAlign:  gui.VAlignMiddle,
                                Spacing: gui.SpacingPx(10),
                                Content: []gui.View{
                                    gui.Label("Status", gui.TextStyle{
                                        Size:  13,
                                        Color: gui.RGB(0x50, 0x50, 0x50),
                                    }),
                                    gui.Canvas(gui.ContainerCfg{
                                        Color:   statusBg,
                                        Radius:  gui.RadiusPx(10),
                                        Padding: gui.NewPadding(4, 12, 4, 12),
                                        Content: []gui.View{
                                            gui.Row(gui.ContainerCfg{
                                                VAlign:  gui.VAlignMiddle,
                                                Spacing: gui.SpacingPx(4),
                                                Content: []gui.View{
                                                    gui.Circle(gui.ContainerCfg{
                                                        Width:  7,
                                                        Height: 7,
                                                        Color:  statusColor,
                                                    }),
                                                    gui.Label(statusText, gui.TextStyle{
                                                        Size:  12,
                                                        Color: statusColor,
                                                    }),
                                                },
                                            }),
                                        },
                                    }),
                                },
                            }),
                        },
                    }),
                },
            }),
        },
    })
}

func truncatePath(path string) string {
    if path == "" {
        return "Not Found"
    }
    if len(path) > 40 {
        return "..." + path[len(path)-37:]
    }
    return path
}

func infoRow(label, value string) gui.View {
    return gui.Row(gui.ContainerCfg{
        VAlign:  gui.VAlignMiddle,
        Spacing: gui.SpacingPx(10),
        Content: []gui.View{
            gui.Label(label, gui.TextStyle{
                Size:  13,
                Color: gui.RGB(0x50, 0x50, 0x50),
            }),
            gui.Label(value, gui.TextStyle{
                Size:  13,
                Color: gui.RGB(0x20, 0x20, 0x20),
            }),
        },
    })
}

func actionButtons(w *gui.Window, app *App) gui.View {
    return gui.Row(gui.ContainerCfg{
        HAlign:  gui.HAlignCenter,
        Sizing:  gui.FillFit,
        Spacing: gui.SpacingPx(8),
        Content: []gui.View{
            actionButton("▶ Start", gui.RGB(0x47, 0xA2, 0x48), func(ctx gui.EventCtx) {
                app := gui.State[App](ctx.Window)
                err := app.startMongoDB()
                if err != nil {
                    app.LastOperation = fmt.Sprintf("Error: %s", err.Error())
                    app.LastOpTime = time.Now().Format("02/01/2006 15:04:05")
                }
            }),
            
            actionButton("⏹ Stop", gui.RGB(0xDC, 0x35, 0x45), func(ctx gui.EventCtx) {
                app := gui.State[App](ctx.Window)
                err := app.stopMongoDB()
                if err != nil {
                    app.LastOperation = fmt.Sprintf("Error: %s", err.Error())
                    app.LastOpTime = time.Now().Format("02/01/2006 15:04:05")
                }
            }),
            
            actionButton("↻ Refresh", gui.RGB(0x1E, 0x40, 0x85), func(ctx gui.EventCtx) {
                app := gui.State[App](ctx.Window)
                app.checkStatus()
            }),
        },
    })
}

func actionButton(text string, color gui.Color, onClick func(gui.EventCtx)) gui.View {
    return gui.Canvas(gui.ContainerCfg{
        Color:   color,
        Radius:  gui.RadiusPx(5),
        Padding: gui.NewPadding(10, 16, 10, 16),
        OnClick: onClick,
        Content: []gui.View{
            gui.Label(text, gui.TextStyle{
                Size:  13,
                Color: gui.RGB(0xFF, 0xFF, 0xFF),
            }),
        },
    })
}

func lastOperationPanel(app *App) gui.View {
    return gui.Canvas(gui.ContainerCfg{
        Color:   gui.RGBA(0xF5, 0xF5, 0xF5, 0xFF),
        Radius:  gui.RadiusPx(6),
        Padding: gui.PadAll(12),
        Sizing:  gui.FillFit,
        Content: []gui.View{
            gui.Column(gui.ContainerCfg{
                Spacing: gui.SpacingPx(6),
                Content: []gui.View{
                    gui.Row(gui.ContainerCfg{
                        VAlign:  gui.VAlignMiddle,
                        Spacing: gui.SpacingPx(6),
                        Content: []gui.View{
                            gui.Circle(gui.ContainerCfg{
                                Width:  16,
                                Height: 16,
                                Color:  gui.RGB(0x60, 0x60, 0x60),
                            }),
                            gui.Label("Last Operation:", gui.TextStyle{
                                Size:  11,
                                Color: gui.RGB(0x50, 0x50, 0x50),
                            }),
                        },
                    }),
                    
                    gui.Column(gui.ContainerCfg{
                        Spacing: gui.SpacingPx(3),
                        Content: []gui.View{
                            gui.Label(app.LastOperation, gui.TextStyle{
                                Size:  12,
                                Color: gui.RGB(0x30, 0x30, 0x30),
                            }),
                            gui.Label(app.LastOpTime, gui.TextStyle{
                                Size:  11,
                                Color: gui.RGB(0x70, 0x70, 0x70),
                            }),
                        },
                    }),
                },
            }),
        },
    })
}

// findMongoDBPath searches for mongod.exe in the bin folder
func (app *App) findMongoDBPath() {
    exePath, _ := os.Executable()
    exeDir := filepath.Dir(exePath)
    
    // Check in bin folder relative to executable
    binPath := filepath.Join(exeDir, "bin", "mongod.exe")
    if _, err := os.Stat(binPath); err == nil {
        app.MongoDBPath = binPath
        return
    }
    
    // Check in current directory's bin folder
    currentDir, _ := os.Getwd()
    binPath = filepath.Join(currentDir, "bin", "mongod.exe")
    if _, err := os.Stat(binPath); err == nil {
        app.MongoDBPath = binPath
        return
    }
    
    app.MongoDBPath = ""
}

// getMongoDBVersion retrieves the MongoDB version
func (app *App) getMongoDBVersion() {
    if app.MongoDBPath == "" {
        app.MongoDBVersion = "Not Found"
        return
    }
    
    cmd := exec.Command(app.MongoDBPath, "--version")
    output, err := cmd.Output()
    if err != nil {
        app.MongoDBVersion = "Unknown"
        return
    }
    
    version := string(output)
    if len(version) > 50 {
        version = version[:50] + "..."
    }
    app.MongoDBVersion = version
}

// startMongoDB starts the MongoDB service
func (app *App) startMongoDB() error {
    if app.MongoDBPath == "" {
        return fmt.Errorf("MongoDB not found in bin folder")
    }
    
    if app.IsRunning {
        return fmt.Errorf("MongoDB is already running")
    }
    
    // Create data directory if not exists
    exePath, _ := os.Executable()
    exeDir := filepath.Dir(exePath)
    dataDir := filepath.Join(exeDir, "data", "db")
    os.MkdirAll(dataDir, 0755)
    
    // Start MongoDB process
    app.Process = exec.Command(app.MongoDBPath, "--dbpath", dataDir, "--port", app.Port)
    
    err := app.Process.Start()
    if err != nil {
        return fmt.Errorf("failed to start MongoDB: %v", err)
    }
    
    app.IsRunning = true
    app.LastOperation = "MongoDB service started successfully."
    app.LastOpTime = time.Now().Format("02/01/2006 15:04:05")
    
    // Monitor process in background
    go func() {
        app.Process.Wait()
        app.IsRunning = false
    }()
    
    return nil
}

// stopMongoDB stops the MongoDB service
func (app *App) stopMongoDB() error {
    if !app.IsRunning || app.Process == nil {
        return fmt.Errorf("MongoDB is not running")
    }
    
    // Kill the process
    err := app.Process.Process.Kill()
    if err != nil {
        return fmt.Errorf("failed to stop MongoDB: %v", err)
    }
    
    app.IsRunning = false
    app.Process = nil
    app.LastOperation = "MongoDB service stopped."
    app.LastOpTime = time.Now().Format("02/01/2006 15:04:05")
    
    return nil
}

// checkStatus checks if MongoDB is actually running
func (app *App) checkStatus() {
    if app.Process != nil {
        // Check if process is still running
        if app.Process.ProcessState != nil && app.Process.ProcessState.Exited() {
            app.IsRunning = false
            app.Process = nil
        }
    }
    
    app.LastOperation = fmt.Sprintf("Status checked. Service is %s.", 
        map[bool]string{true: "running", false: "stopped"}[app.IsRunning])
    app.LastOpTime = time.Now().Format("02/01/2006 15:04:05")
}