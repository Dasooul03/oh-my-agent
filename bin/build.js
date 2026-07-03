const { execSync } = require('child_process');
const path = require('path');
const fs = require('fs');

const platform = process.platform;
const binaryName = platform === 'win32' ? 'oma.exe' : 'oma';
const binaryPath = path.join(__dirname, binaryName);

if (fs.existsSync(binaryPath)) {
  process.exit(0);
}

const rootDir = path.join(__dirname, '..');
console.log('Building oma binary...');
try {
  execSync(`go build -o "${binaryPath}" .`, { cwd: rootDir, stdio: 'inherit' });
  console.log('oma binary built successfully.');
} catch (e) {
  console.error('Failed to build oma. Make sure Go is installed (https://go.dev/dl/).');
  process.exit(1);
}
