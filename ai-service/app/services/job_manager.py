from queue import Queue
from threading import Lock
from uuid import uuid4


class JobManager:
    def __init__(self):
        self.jobs = {}
        self.job_queue = Queue()
        self.lock = Lock()

    def enqueue(self, job_data: dict) -> str:
        job_id = str(uuid4())

        job = {
            "job_id": job_id,
            "document_id": job_data["document_id"],
            "storage_key": job_data["storage_key"],
            "original_filename": job_data["original_filename"],
            "mime_type": job_data["mime_type"],
            "options": job_data["options"],
            "status": "QUEUED",
            "message": "Document processing job accepted and queued.",
        }

        with self.lock:
            self.jobs[job_id] = job

        self.job_queue.put(job_id)

        return job

    def get_job(self, job_id: str):
        with self.lock:
            return self.jobs.get(job_id)

    def cancel_job(self, job_id: str):
        with self.lock:
            job = self.jobs.get(job_id)

            if job is None:
                return None

            if job["status"] != "QUEUED":
                return False

            job["status"] = "CANCELLED"
            job["message"] = "Document processing job cancelled."

            return True
        return False


job_manager = JobManager()
