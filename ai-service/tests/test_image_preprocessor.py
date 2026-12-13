from pathlib import Path

import cv2
from app.ingestion.document_loader import DocumentLoader
from app.ingestion.pdf_renderer import PDFRenderer
from app.preprocessing.image_preprocessor import ImagePreprocessor
from app.storage.local import LocalStorageProvider


def test_image_preprocessor():

    storage = LocalStorageProvider()
    loader = DocumentLoader(storage)
    renderer = PDFRenderer(dpi=300)
    preprocessor = ImagePreprocessor()

    pdf_bytes = loader.load("documents/sample2.pdf")

    images = renderer.render_all_pages(pdf_bytes)

    output_dir = Path("temp/preprocessed")
    output_dir.mkdir(parents=True, exist_ok=True)

    for index, image_bytes in enumerate(images, start=1):
        processed_image = preprocessor.preprocess(image_bytes)

        output_path = output_dir / f"page_{index}.png"

        success = cv2.imwrite(str(output_path), processed_image)

        if not success:
            raise RuntimeError("Unable to save processed image.")

        print(f"Processed page {index}: {output_path}")


if __name__ == "__main__":
    test_image_preprocessor()
