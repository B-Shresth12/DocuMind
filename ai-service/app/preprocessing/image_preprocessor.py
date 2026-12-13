
import cv2
import numpy as np


class ImagePreprocessor:

    def decode_image(self, image_bytes: bytes) -> np.ndarray:
        """Convert image bytes into an OpenCV image."""

        image_array = np.frombuffer(image_bytes, dtype=np.uint8)
        image = cv2.imdecode(image_array, cv2.IMREAD_COLOR)

        if image is None:
            raise ValueError("Unable to decode image.")

        return image

    def deskew(self, image: np.ndarray) -> np.ndarray:
        """Correct small document rotation."""

        gray = cv2.cvtColor(image, cv2.COLOR_BGR2GRAY)

        inverted = cv2.threshold(
            gray,
            0,
            255,
            cv2.THRESH_BINARY_INV + cv2.THRESH_OTSU
        )[1]

        coordinates = np.column_stack(np.where(inverted > 0))

        if len(coordinates) < 100:
            return image

        angle = cv2.minAreaRect(coordinates)[-1]

        if angle < -45:
            angle = -(90 + angle)
        else:
            angle = -angle

        if abs(angle) > 5:
            return image

        height, width = image.shape[:2]

        center = (width // 2, height // 2)

        matrix = cv2.getRotationMatrix2D(
            center,
            angle,
            1.0
        )

        return cv2.warpAffine(
            image,
            matrix,
            (width, height),
            flags=cv2.INTER_CUBIC,
            borderMode=cv2.BORDER_REPLICATE
        )

    def enhance_contrast(self, image: np.ndarray) -> np.ndarray:
        """Improve local contrast without converting to binary."""

        lab = cv2.cvtColor(image, cv2.COLOR_BGR2LAB)

        l_channel, a_channel, b_channel = cv2.split(lab)

        clahe = cv2.createCLAHE(
            clipLimit=2.0,
            tileGridSize=(8, 8)
        )

        enhanced_l = clahe.apply(l_channel)

        enhanced = cv2.merge([
            enhanced_l,
            a_channel,
            b_channel
        ])

        return cv2.cvtColor(
            enhanced,
            cv2.COLOR_LAB2BGR
        )

    def preprocess(self, image_bytes: bytes) -> np.ndarray:
        image = self.decode_image(image_bytes)

        image = self.deskew(image)

        image = self.enhance_contrast(image)

        return image

    def encode_image(self, image: np.ndarray) -> bytes:
        """Convert OpenCV image back into PNG bytes."""

        success, encoded = cv2.imencode(".png", image)

        if not success:
            raise ValueError("Unable to encode processed image.")

        return encoded.tobytes()
