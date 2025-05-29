-- Experiment Fixtures
INSERT INTO experiments (id, name, description, created, modified) VALUES
(x'0196fdc845ba2da5f6e3df8f6af18dae', 'Prompt Engineering', 'Explore how prompt wording affects model performance', '2023-10-01 10:00:00', '2023-10-01 10:00:00'),
(x'0196fdc845ba992a00cdde1dc8b55363', 'Model Comparison', 'Gemini vs. Claude', '2023-10-02 11:00:00', '2023-10-02 11:00:00'),
(x'0196fdc845ba3f9944cafb4398e1416a', 'Sampling', 'top-k vs. top-p', '2023-10-03 12:00:00', '2023-10-03 12:00:00')
;

-- Task fixtures
INSERT INTO tasks (id, experiment_id, name, description, type, created, modified) VALUES
(x'0196fdc845ba75f266e3911ca4df4af6', x'0196fdc845ba2da5f6e3df8f6af18dae', 'Summarization task', 'Generate PDF summaries', 'summarization', '2023-10-01 00:00:00', '2023-10-01 00:00:00'),
(x'0196fdc845ba5b3526d2b7eb02f20574', x'0196fdc845ba992a00cdde1dc8b55363', 'Translator', 'English to French translation', 'translation', '2023-10-02 00:00:00', '2023-10-02 00:00:00'),
(x'0196fdc845bafc32e823c58472016a4d', x'0196fdc845ba3f9944cafb4398e1416a', 'Text generation task', 'Generate text based on input', 'generation', '2023-10-03 00:00:00', '2023-10-03 00:00:00')
;

-- Prompt templates
INSERT INTO prompt_templates (id, task_id, created, modified) VALUES
(x'0196fdc845ba12253b62e62e498ccb1f', x'0196fdc845ba75f266e3911ca4df4af6', '2023-10-01 00:00:00', '2023-10-01 00:00:00'),
(x'0196fdc845ba78a01ef32a86fe832984', x'0196fdc845ba5b3526d2b7eb02f20574', '2023-10-02 00:00:00', '2023-10-02 00:00:00'),
(x'0196fdc845ba2d43635fb2c546fb3fec', x'0196fdc845bafc32e823c58472016a4d', '2023-10-03 00:00:00', '2023-10-03 00:00:00')
;

-- Metrics fixtures
INSERT INTO metrics (id, task_id, name, description, type, created, modified) VALUES
(x'0196fdc845ba9791234ec7b0efc57db4', x'0196fdc845ba75f266e3911ca4df4af6', 'Correct Length', 'The output is the correct length', 'boolean', '2023-10-01 00:00:00', '2023-10-01 00:00:00'),
(x'0196fdc845ba2fcc4bf47605306823c0', x'0196fdc845ba75f266e3911ca4df4af6', 'Helpfulness', 'The summary is helpful', '5-point-likert', '2023-10-01 00:00:00', '2023-10-01 00:00:00'),
(x'0196fdc845ba9ae6afb3e7b9f74a6630', x'0196fdc845ba5b3526d2b7eb02f20574', 'Correct Translation', 'The translation is correct', 'boolean', '2023-10-02 00:00:00', '2023-10-02 00:00:00'),
(x'0196fdc845ba442a198c985bde80e3a5', x'0196fdc845bafc32e823c58472016a4d', 'No Confabulations', 'The generated text contains no confabulations', 'boolean', '2023-10-03 00:00:00', '2023-10-03 00:00:00')
;

-- Test cases
INSERT INTO test_cases (id, task_id, inputs, output, output_type, created, modified) VALUES
(x'01971c8b6ab06c9e92a7428f3a20f7ae', x'0196fdc845ba75f266e3911ca4df4af6', '{"text": {"type": "string", "value": "This is a document"}}', 'This is a summary of the document', 'text', '2023-10-01 00:00:00', '2023-10-01 00:00:00'),
(x'01971c8b6ab05cc2d2e8a3b078ab2d76', x'0196fdc845ba5b3526d2b7eb02f20574', '{"input": {"type": "string", "value": "Hello, how are you?"}}', 'Bonjour, comment ça va?', 'text', '2023-10-02 00:00:00', '2023-10-02 00:00:00'),
(x'01971c8b6ab0b8a4316f933b7e28e2f7', x'0196fdc845bafc32e823c58472016a4d', '{"input": {"type": "string", "value": "Generate an example JSON object"}, "num_keys": {"type": "uint", "value": 1}}', '{"key": "value"}', 'json', '2023-10-03 00:00:00', '2023-10-03 00:00:00'),
(x'01971c8beb63110baac8c087731294f1', x'0196fdc845bafc32e823c58472016a4d', '{"input": {"type": "string", "value": "What is the answer to the ultimate question of life, the universe, and everything?"}}', '42', 'text', '2023-10-03 00:00:00', '2023-10-03 00:00:00')
;

-- Message templates
INSERT INTO message_templates (id, prompt_template_id, idx, role, content, type, created, modified) VALUES
(x'0196fdc845ba3662ce7ec1e2b514d299', x'0196fdc845ba12253b62e62e498ccb1f', 0, 'system', 'You are a helpful assistant', 'f-string', '2023-10-01 00:00:00', '2023-10-01 00:00:00'),
(x'0196fdc845ba383cd824901929c04e1a', x'0196fdc845ba12253b62e62e498ccb1f', 1, 'user', 'Write a summary of the following text: {text}', 'f-string', '2023-10-01 00:00:00', '2023-10-01 00:00:00'),
(x'0196fdc845ba77fb4a1d88202e4aa931', x'0196fdc845ba78a01ef32a86fe832984', 0, 'user', 'Translate the following text from English to French: {input}', 'f-string', '2023-10-02 00:00:00', '2023-10-02 00:00:00'),
(x'0196fdc845ba51e9839d7da4a21141ab', x'0196fdc845ba2d43635fb2c546fb3fec', 0, 'user', 'Generate text based on the following input: {{input}}', 'jinja', '2023-10-03 00:00:00', '2023-10-03 00:00:00')
;

-- Task templates
INSERT INTO task_templates (id, prompt_template_id, name, description, type, parameters, created, modified) VALUES
(x'0196fdc845bac50e84483f26539b048c', x'0196fdc845ba12253b62e62e498ccb1f', 'Summarization task', 'Generate text summaries', 'summarization', '{"max_new_tokens": 100}', '2023-10-01 00:00:00', '2023-10-01 00:00:00'),
(x'0196fdc845ba62e6530150d83d72ea09', x'0196fdc845ba78a01ef32a86fe832984', 'English to French translation', 'Translate English to French', 'translation', '{"temperature": 0.7}', '2023-10-02 00:00:00', '2023-10-02 00:00:00'),
(x'0196fdc845ba9574077749095a7df1ce', x'0196fdc845ba2d43635fb2c546fb3fec', 'Text generation task', 'Generate text based on input', 'generation', '{"top_k": 0.2}', '2023-10-03 00:00:00', '2023-10-03 00:00:00')
;