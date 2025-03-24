const { app, BrowserWindow, ipcMain } = require('electron');
const path = require('path');
const { spawn } = require('child_process');
const fs = require('fs');

let mainWindow;
let backendProcess;

function createWindow() {
  mainWindow = new BrowserWindow({
    width: 1200,
    height: 800,
    webPreferences: {
      nodeIntegration: true,
      contextIsolation: false
    }
  });

  // In development, load from Vite dev server
  if (process.env.NODE_ENV === 'development') {
    mainWindow.loadURL('http://localhost:5173');
  } else {
    // In production, load the built files
    mainWindow.loadFile(path.join(__dirname, '../dist/index.html'));
  }
}

// Start the backend server
ipcMain.handle('startBackend', async () => {
  return new Promise((resolve, reject) => {
    const backendPath = path.join(__dirname, '../backend');
    backendProcess = spawn('go', ['run', 'main.go'], {
      cwd: backendPath,
      stdio: 'pipe'
    });

    backendProcess.stdout.on('data', (data) => {
      console.log(`Backend stdout: ${data}`);
    });

    backendProcess.stderr.on('data', (data) => {
      console.error(`Backend stderr: ${data}`);
    });

    backendProcess.on('close', (code) => {
      console.log(`Backend process exited with code ${code}`);
    });

    // Wait a bit to check if the server started successfully
    setTimeout(async () => {
      try {
        const response = await fetch('http://localhost:8080/health');
        if (response.ok) {
          resolve();
        } else {
          reject(new Error('Server failed to start'));
        }
      } catch (error) {
        reject(error);
      }
    }, 2000);
  });
});

// Update the configuration
ipcMain.handle('updateConfig', async (event, config) => {
  const envPath = path.join(__dirname, '../frontend/.env');
  const envContent = Object.entries(config)
    .map(([key, value]) => `${key}=${value}`)
    .join('\n');
  
  fs.writeFileSync(envPath, envContent);
  return true;
});

app.whenReady().then(createWindow);

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit();
  }
});

app.on('activate', () => {
  if (BrowserWindow.getAllWindows().length === 0) {
    createWindow();
  }
});

// Clean up backend process when app closes
app.on('before-quit', () => {
  if (backendProcess) {
    backendProcess.kill();
  }
}); 