import pymupdf


class PDFRenderer:
    def __init__(self, dpi: int = 300):
        self.dpi = dpi

    def render_page(self, pdf_bytes: bytes, page_number: int) -> bytes:
        """
        Render a PDF page into png image bytes
        page_number is zero-indexed
        """
        document = pymupdf.open(stream=pdf_bytes, filetype="pdf")

        try:
            if page_number < 0 or page_number >= len(document):
                raise ValueError("Invalid PDF page number")

            page = document.load_page(page_number)

            scale = self.dpi / 72

            matrix = pymupdf.Matrix(scale, scale)

            pixmap = page.get_pixmap(
                matric=matrix,
                colorspace=pymupdf.csRGB,
                alpha=False,
            )

            return pixmap.tobytes("png")

        finally:
            document.close()

    def render_all_pages(self, pdf_bytes: bytes) -> list[bytes]:
        """
        Render every PDF page into PNG image bytes
        """

        document = pymupdf.open(stream=pdf_bytes, filetype="pdf")

        try:
            images = []
            scale = self.dpi / 72
            matrix = pymupdf.Matrix(scale, scale)

            for page in document:
                pixmap = page.get_pixmap(
                    matrix=matrix,
                    colorspace=pymupdf.csRGB,
                    alpha=False,
                )

                images.append(pixmap.tobytes("png"))

            return images

        finally:
            document.close()
