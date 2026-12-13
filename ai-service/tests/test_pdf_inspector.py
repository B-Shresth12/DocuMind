
from app.ingestion.document_loader import DocumentLoader
from app.ingestion.pdf_inspector import PDFInspector
from app.storage.local import LocalStorageProvider


def test_pdf_inspection():

    storage = LocalStorageProvider()
    loader = DocumentLoader(storage)
    inspector = PDFInspector()

    storage_key = "documents/sample2.pdf"

    pdf_bytes = loader.load(storage_key)

    result = inspector.inspect(pdf_bytes)

    print("\nPDF Inspection Result")
    print("--------------------")
    print(f"Type: {result['document_type']}")
    print(f"Total pages: {result['total_pages']}")
    print(f"Pages with text: {result['pages_with_text']}")
    print(f"Pages needing OCR: {result['pages_needing_ocr']}")

    for page in result["pages"]:
        print(
            f"Page {page['page_number']}: "
            f"text_length={page['text_length']}, "
            f"needs_ocr={page['needs_ocr']}"
        )


if __name__ == "__main__":
    test_pdf_inspection()
