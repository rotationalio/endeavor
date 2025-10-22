-- Adds a computed metric for "Prompt-Response Coherence"
BEGIN;

INSERT INTO computed_metrics (id, name, description, type, widget) VALUES
    (decode('0195a0f5445fcbee3c53ae7add8e6e6f', 'hex'), 'Prompt-Response Coherence', 'The Prompt-Response Coherence is a similarity score that measures how well an LLMs output corresponds to the prompt given to the LLM.', 'pr-coherence', '0');

COMMIT;
