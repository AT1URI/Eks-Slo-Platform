import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  stages: [
    { duration: "30s", target: 50 },
    { duration: "1m", target: 200 },
    { duration: "30s", target: 0 },
  ],
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<150", "p(99)<250"],
  },
};

const BASE_URL = __ENV.BASE_URL || "http://localhost:8000";

export default function () {
  const topicsRes = http.get(`${BASE_URL}/api/topics`);
  check(topicsRes, { "topics 200": (r) => r.status === 200 });

  const quizRes = http.get(`${BASE_URL}/api/quiz/kubernetes`);
  check(quizRes, { "quiz 200": (r) => r.status === 200 });

  sleep(0.2);
}
