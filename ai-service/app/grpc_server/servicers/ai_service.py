import grpc
from generated.documind.ai.v1 import ai_service_pb2, ai_service_pb2_grpc

from app.services.job_manager import job_manager


class AIServiceServicer(ai_service_pb2_grpc.AIServiceServicer):
    def HealthCheck(self, request, context):
        return ai_service_pb2.HealthCheckResponse(
            status="SERVING", service="DocuMind AI Service", version="1.0.0"
        )

    def ProcessDocument(self, request, context):
        # Validation
        if not request.document_id.strip():
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "document_id is required")

        if not request.storage_key.strip():
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "storage_key is required")

        if not request.original_filename.strip():
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT, "original_filename is required"
            )

        if not request.mime_type.strip():
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "mime_type is required")

        if not (
            request.options.enable_ocr or request.options.enable_structured_extraction
        ):
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                "At least one processing option must be enabled.",
            )

        job = job_manager.enqueue(
            {
                "document_id": request.document_id,
                "storage_key": request.storage_key,
                "original_filename": request.original_filename,
                "mime_type": request.mime_type,
                "options": {
                    "enable_ocr": request.options.enable_ocr,
                    "enable_structured_extraction": (
                        request.options.enable_structured_extraction
                    ),
                },
            }
        )

        return ai_service_pb2.ProcessDocumentResponse(
            job_id=job["job_id"],
            status=ai_service_pb2.ProcessingStatus.Value(
                f"PROCESSING_STATUS_{job['status']}"
            ),
            message=job["message"],
        )

    def GetProcessingStatus(self, request, context):
        if not request.job_id.strip():
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                "job_id is required.",
            )

        job = job_manager.get_job(request.job_id)

        if job is None:
            context.abort(
                grpc.StatusCode.NOT_FOUND,
                "Processing job not found.",
            )

        return ai_service_pb2.GetProcessingStatusResponse(
            job_id=job["job_id"],
            document_id=job["document_id"],
            status=ai_service_pb2.ProcessingStatus.Value(
                f"PROCESSING_STATUS_{job['status']}"
            ),
            message=job["message"],
        )

    def CancelProcessing(self, request, context):
        if not request.job_id.strip():
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                "job_id is required.",
            )

        result = job_manager.cancel_job(request.job_id)

        if result is None:
            context.abort(
                grpc.StatusCode.NOT_FOUND,
                "Processing job not found.",
            )

        if result is False:
            return ai_service_pb2.CancelProcessingResponse(
                job_id=request.job_id,
                cancelled=False,
                message="Job cannot be cancelled because it is no longer queued.",
            )
        print("test")

        return ai_service_pb2.CancelProcessingResponse(
            job_id=request.job_id,
            cancelled=True,
            message="Document processing job cancelled successfully.",
        )
