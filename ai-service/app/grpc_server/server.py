from concurrent import futures

import grpc  # pyright: ignore[reportMissingModuleSource]
from generated.documind.ai.v1 import ai_service_pb2_grpc

from app.grpc_server.servicers.ai_service import AIServiceServicer


def serve():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))

    ai_service_pb2_grpc.add_AIServiceServicer_to_server(
        AIServiceServicer(),
        server,
    )

    server.add_insecure_port("127.0.0.1:50051")

    server.start()

    print("Document AI Service running on 127.0.0.1:50051")

    server.wait_for_termination()
