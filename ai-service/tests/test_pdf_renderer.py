
from pathlib import Path

from app.ingestion.document_loader import DocumentLoader
from app.ingestion.pdf_renderer import PDFRenderer
from app.storage.local import LocalStorageProvider


def test_pdf_renderer():

    storage = LocalStorageProvider()
    loader = DocumentLoader(storage)
    renderer = PDFRenderer(dpi=300)

    pdf_bytes = loader.load("documents/sample2.pdf")

    images = renderer.render_all_pages(pdf_bytes)

    output_dir = Path("temp/rendered")
    output_dir.mkdir(parents=True, exist_ok=True)

    for index, image_bytes in enumerate(images, start=1):

        output_path = output_dir / f"page_{index}.png"

        output_path.write_bytes(image_bytes)

        print(f"Rendered page {index}: {output_path}")
        print(f"Image size: {len(image_bytes)} bytes")


if __name__ == "__main__":
    test_pdf_renderer()
