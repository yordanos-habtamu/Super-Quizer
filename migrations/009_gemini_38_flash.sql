-- Update default Gemini model to gemini-3.8-flash for existing stored keys using older defaults

UPDATE llm_api_keys
SET default_model = 'gemini-3.8-flash', updated_at = CURRENT_TIMESTAMP
WHERE provider = 'gemini' AND default_model IN ('gemini-2.5-flash', 'gemini-3.5-flash');
