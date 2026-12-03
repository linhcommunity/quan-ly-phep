# Frontend

The UI is built with Svelte and Vite.

## Development

```sh
cd frontend
npm install
npm run dev
```

## Build and run with Go

Build the frontend before compiling the Go server. The resulting `frontend/dist`
files are embedded into the server binary at compile time.

```sh
cd frontend
npm run build
cd ..
go build -o quan-ly-phep ./cmd/server
./quan-ly-phep
```

The server listens on port `8080`. On Windows, SQLite data is stored in the
current user's config directory at `QuanLyPhep/data/don_vi.db`; on other
platforms, it is stored in `data/don_vi.db` next to the executable. On Windows,
the server migrates an existing database from the executable or current
working directory on first launch.

The frontend build targets Microsoft Edge 92 and includes polyfills for the
array methods used by the Gantt dependency. A current browser version is still
recommended for security.

To use an existing database in another location, set
`QUAN_LY_PHEP_DATA_DIR` to the directory containing `don_vi.db` before starting
the server. The server logs the database path it opened.
