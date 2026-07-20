-- Model list query filter fixtures (requires base_refs.sql).

INSERT INTO providers (id, name, slug, endpoint, catalog_url)
VALUES
    (x'00000000000040008000000000000052', 'Filter Provider B', 'filter-provider-b', 'https://fixture.example/provider-b', 'https://fixture.example/provider-b/catalog');

INSERT INTO models (
    id, provider_id, name, slug, author, published,
    input_modality, output_modality, context_size,
    input_cost, output_cost, tpm_limit, rpm_limit,
    is_moderated, api_type, auth_type, restricted
) VALUES
    (x'00000000000040008000000000000060', x'00000000000040008000000000000011', 'Filter Baseline', 'filter-baseline', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000061', x'00000000000040008000000000000011', 'Filter Restricted', 'filter-restricted', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 1),
    (x'00000000000040008000000000000062', x'00000000000040008000000000000011', 'Filter Provider A', 'filter-provider-a', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000063', x'00000000000040008000000000000052', 'Filter Provider B', 'filter-provider-b-model', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000064', x'00000000000040008000000000000011', 'Filter Author Alice', 'filter-author-alice', 'Alice', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000065', x'00000000000040008000000000000011', 'Filter Author Bob', 'filter-author-bob', 'Bob', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000066', x'00000000000040008000000000000011', 'Filter Published Early', 'filter-published-early', 'Baseline Author', '2024-01-01T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000067', x'00000000000040008000000000000011', 'Filter Published Late', 'filter-published-late', 'Baseline Author', '2025-06-01T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000068', x'00000000000040008000000000000011', 'Filter Text Text', 'filter-text-text', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000069', x'00000000000040008000000000000011', 'Filter Image Audio', 'filter-image-audio', 'Baseline Author', '2024-06-15T00:00:00Z', 2, 4, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'0000000000004000800000000000006a', x'00000000000040008000000000000011', 'Filter Context Small', 'filter-context-small', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 4096, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'0000000000004000800000000000006b', x'00000000000040008000000000000011', 'Filter Context Large', 'filter-context-large', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 128000, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'0000000000004000800000000000006c', x'00000000000040008000000000000011', 'Filter Cheap', 'filter-cheap', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0010, 0.0020, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'0000000000004000800000000000006d', x'00000000000040008000000000000011', 'Filter Expensive', 'filter-expensive', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 1.0000, 2.0000, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'0000000000004000800000000000006e', x'00000000000040008000000000000011', 'Filter Limits Low', 'filter-limits-low', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 100, 10, NULL, 'mock', 'api_key', 0),
    (x'0000000000004000800000000000006f', x'00000000000040008000000000000011', 'Filter Limits High', 'filter-limits-high', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 10000, 1000, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000070', x'00000000000040008000000000000011', 'Filter Moderated', 'filter-moderated', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, 1, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000071', x'00000000000040008000000000000011', 'Filter Unmoderated', 'filter-unmoderated', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, 0, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000072', x'00000000000040008000000000000011', 'Filter API Mock', 'filter-api-mock', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000073', x'00000000000040008000000000000011', 'Filter API Completions', 'filter-api-completions', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'oai_completions', 'api_key', 0),
    (x'00000000000040008000000000000074', x'00000000000040008000000000000011', 'Filter Auth API Key', 'filter-auth-api-key', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'api_key', 0),
    (x'00000000000040008000000000000075', x'00000000000040008000000000000011', 'Filter Auth Token', 'filter-auth-token', 'Baseline Author', '2024-06-15T00:00:00Z', 1, 1, 8192, 0.0100, 0.0200, 5000, 500, NULL, 'mock', 'token', 0);
