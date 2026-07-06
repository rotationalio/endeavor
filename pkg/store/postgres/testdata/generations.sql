INSERT INTO llms_v1 (id, name, slug, endpoint) VALUES
    (decode('0199ce841f3457c51f75db64ed9e6596', 'hex'), 'GPT-4', 'gpt-4', 'https://api.openai.com/v1/chat/completions')
;

INSERT INTO agents_v1 (id, name, slug, description) VALUES
     (decode('0199ce7eeb587e2e97012aa685ee0534', 'hex'), 'cinephile', 'cinephile', 'An agent that specializes in movie review analysis.')
;

INSERT INTO tasks_v1 (id, agent_id, name, slug, description, input_type, output_type) VALUES
    (decode('0199ce80d70a95f2d7501cc40212c8e7', 'hex'), decode('0199ce7eeb587e2e97012aa685ee0534', 'hex'), 'compute-sentiment', 'compute-sentiment', 'Compute the sentiment of a movie review.', 'text/plain', 'application/json')
;

INSERT INTO testcases_v1 (id, task_id, name, input_context, input_type, output_type) VALUES
    (decode('0199ce827328dc3b5217fca5b6871304', 'hex'), decode('0199ce80d70a95f2d7501cc40212c8e7', 'hex'), 'positive-review', '{"context": "I absolutely loved this movie! The plot was thrilling and the characters were well-developed."}'::JSONB, 'text/plain', 'application/json'),
    (decode('0199ce82902d1081bf4bb3323eff6fb5', 'hex'), decode('0199ce80d70a95f2d7501cc40212c8e7', 'hex'), 'negative-review', '{"context": "This movie was a complete waste of time. The story was boring and the acting was terrible."}'::JSONB, 'text/plain', 'application/json'),
    (decode('0199ce82a849a4a320ecaaf2df238193', 'hex'), decode('0199ce80d70a95f2d7501cc40212c8e7', 'hex'), 'neutral-review', '{"context": "The movie was okay. It had some good moments, but overall it was just average."}'::JSONB, 'text/plain', 'application/json')
;

INSERT INTO experiments_v1 (id, name, slug, status, task_id, llm_id) VALUES
    (decode('0199ce854ab78e44c5c6cf09bbf051d6', 'hex'), 'baseline', 'baseline', 'review', decode('0199ce80d70a95f2d7501cc40212c8e7', 'hex'), decode('0199ce841f3457c51f75db64ed9e6596', 'hex'))
;


INSERT INTO experiment_runs_v1 (id, experiment_id, status) VALUES
    (decode('0199ce88502e997950a618a3e5892fb9', 'hex'), decode('0199ce854ab78e44c5c6cf09bbf051d6', 'hex'), 'completed')
;

INSERT INTO generations_v1 (id, task_id, experiment_id, name, llm_slug, output, output_type, input_tokens, output_tokens, total_tokens, inference_start, latency, api_cost, energy_cost) VALUES
    (decode('0199ce8b519f9aafa6c0f3a70a058154', 'hex'), decode('0199ce80d70a95f2d7501cc40212c8e7', 'hex'), decode('0199ce854ab78e44c5c6cf09bbf051d6', 'hex'), 'positive', 'gpt-4', '{"sentiment": "positive", "confidence": 0.95}', 'application/json', 15, 10, 25, NOW(), 10, 13, 15),
    (decode('0199ce8ca12c1033471a875dfd568357', 'hex'), decode('0199ce80d70a95f2d7501cc40212c8e7', 'hex'), decode('0199ce854ab78e44c5c6cf09bbf051d6', 'hex'), 'negative', 'gpt-4', '{"sentiment": "negative", "confidence": 0.85}', 'application/json', 14, 10, 24, NOW(), 12, 11, 12),
    (decode('0199ce8cc2d453a4e6f3037de4a5abec', 'hex'), decode('0199ce80d70a95f2d7501cc40212c8e7', 'hex'), decode('0199ce854ab78e44c5c6cf09bbf051d6', 'hex'), 'neutral', 'gpt-4', '{"sentiment": "neutral", "confidence": 0.75}', 'application/json', 13, 10, 23, NOW(), 11, 10, 10)
;

INSERT INTO experiment_run_tasks_v1 (run_id, testcase_id, generation_id, status, created) VALUES
    (decode('0199ce88502e997950a618a3e5892fb9', 'hex'), decode('0199ce827328dc3b5217fca5b6871304', 'hex'), decode('0199ce8b519f9aafa6c0f3a70a058154', 'hex'), 'completed', '2024-10-01 10:00:00'),
    (decode('0199ce88502e997950a618a3e5892fb9', 'hex'), decode('0199ce82902d1081bf4bb3323eff6fb5', 'hex'), decode('0199ce8ca12c1033471a875dfd568357', 'hex'), 'completed', '2024-10-01 10:05:00'),
    (decode('0199ce88502e997950a618a3e5892fb9', 'hex'), decode('0199ce82a849a4a320ecaaf2df238193', 'hex'), decode('0199ce8cc2d453a4e6f3037de4a5abec', 'hex'), 'completed', '2024-10-01 10:10:00')
;