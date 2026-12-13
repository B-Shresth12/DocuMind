from app.ingestion.document_loader import DocumentLoader
from app.storage.local import LocalStorageProvider


def test_load_pdf():
    storage = LocalStorageProvider()
    loader = DocumentLoader(storage)

    storage_key = "documents/sample.pdf"

    document = loader.load(storage_key)

    assert isinstance(document, bytes)
    assert len(document) > 0

    print("Document loaded successfully.")
    print(f"Document size: {len(document)} bytes")


if __name__ == "__main__":
    test_load_pdf()
