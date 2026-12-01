from generated.documind.ai.v1 import ai_service_pb2, ai_service_pb2_grpc


class AIServiceServicer(ai_service_pb2_grpc.AIServiceServicer):
    def HealthCheck(self, request, context):
        return ai_service_pb2.HealthCheckResponse(
            status="SERVING", service="DocuMind AI Service", version="1.0.0"
        )
