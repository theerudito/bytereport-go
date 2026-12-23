# Bibliotecas nativas

Este directorio lo produce `scripts/build-native.sh`. No se edita a mano ni se versiona.

- `include/bytereport_ffi/bytereport_ffi.h`: copia generada de la cabecera C.
- `windows_amd64/`: `bytereport_ffi.dll` y `bytereport_ffi.dll.lib`.
- `linux_amd64/` y `linux_arm64/`: `libbytereport_ffi.so`.
- `darwin_amd64/` y `darwin_arm64/`: `libbytereport_ffi.dylib`.

Los binarios de release por plataforma los debe producir el pipeline de release, que todavía no está escrito.
