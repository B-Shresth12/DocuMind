import pymupdf


class PDFInspector:
    def inspect(self, pdf_bytes: bytes) -> dict:
        """
        Inspect a PDF and determine which pages
        contain extractable text or scanned content.
        """

        document = pymupdf.open(stream=pdf_bytes, filetype="pdf")

        pages = []

        for page_number, page in enumerate(document, start=1):
            text = page.get_text("text").strip()

            pages.append(
                {
                    "page_number": page_number,
                    "text_length": len(text),
                    "has_text": len(text) > 0,
                    "needs_ocr": len(text) == 0,
                }
            )

        total_pages = len(pages)
        pages_with_text = sum(1 for page in pages if page["has_text"])
        pages_needing_ocr = total_pages - pages_with_text

        if pages_with_text == total_pages:
            document_type = "TEXT_BASED"
        elif pages_needing_ocr == total_pages:
            document_type = "SCANNED"
        else:
            document_type = "MIXED"

        result = {
            "document_type": document_type,
            "total_pages": total_pages,
            "pages_with_text": pages_with_text,
            "pages_needing_ocr": pages_needing_ocr,
            "pages": pages,
        }

        document.close()

        return result
