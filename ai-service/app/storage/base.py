from abc import ABC, abstractmethod
from typing import BinaryIO


class StorageProvider(ABC):
    @abstractmethod
    def exists(self, storage_key: str) -> bool:
        """Checking if a file exists"""
        pass

    @abstractmethod
    def open(self, storage_key: str) -> BinaryIO:
        """Open a file in binary read mode"""
        pass

    @abstractmethod
    def get_size(self, storage_key: str) -> int:
        """Return the file size in bytes"""
        pass
