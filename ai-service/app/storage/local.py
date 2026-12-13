import os
from pathlib import Path
from typing import BinaryIO

from app.storage.base import StorageProvider


class LocalStorageProvider(StorageProvider):
    def __init__(self, storage_root: str | None = None):
        root = storage_root or os.getenv("DOCUMIND_STORAGE_ROOT", "./storage")

        self.storage_root = Path(root).resolve()
        self.storage_root.mkdir(parents=True, exist_ok=True)

    def _resolve_path(self, storage_key: str) -> Path:
        if not storage_key.strip():
            raise ValueError("Storage key cannot be empty.")

        file_path = (self.storage_root / storage_key).resolve()

        # Prevent accessing files outside the storage directory.
        try:
            file_path.relative_to(self.storage_root)
        except ValueError:
            raise ValueError("Invalid storage key.")

        return file_path

    def exists(self, storage_key: str) -> bool:
        return self._resolve_path(storage_key).is_file()

    def open(self, storage_key: str) -> BinaryIO:
        file_path = self._resolve_path(storage_key)

        if not file_path.is_file():
            raise FileNotFoundError(
                f"Document not found: {storage_key}"
            )

        return file_path.open("rb")

    def get_size(self, storage_key: str) -> int:
        file_path = self._resolve_path(storage_key)

        if not file_path.is_file():
            raise FileNotFoundError(
                f"Document not found: {storage_key}"
            )

        return file_path.stat().st_size