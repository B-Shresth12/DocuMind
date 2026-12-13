from app.storage.base import StorageProvider


class DocumentLoader:
    def __init__(self, storage: StorageProvider):
        self.storage = storage

    def load(self, storage_key: str) -> bytes:
        if not self.storage.exists(storage_key=storage_key):
            raise FileNotFoundError(f"Document not found: {storage_key}")

        with self.storage.open(storage_key=storage_key) as file:
            return file.read()
