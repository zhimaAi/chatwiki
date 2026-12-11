import { safeParseJson } from './agent-process'

export function chatVariableCacheKey(userId, robotKey, scope = 'chat') {
  return userId && robotKey ? `chat-variable-cache:${JSON.stringify([String(userId), robotKey, scope])}` : ''
}

function definitionKey(fields) {
  return JSON.stringify(fields.map((field) => {
    const options = safeParseJson(field.options, [])
    return [
      field.variable_key, field.id, field.variable_type, field.variable_name,
      String(field.must_input ?? ''), String(field.max_input_length ?? ''), String(field.default_value ?? ''),
      Array.isArray(options) ? options.map(({ key, label }) => [key, label]) : []
    ]
  }).sort(([first], [second]) => first.localeCompare(second)))
}

export function restoreChatVariables(variables, cacheKey) {
  const fields = variables.wait_variables || []
  const saved = variables.fill_variables || []
  const definition = definitionKey(fields)
  let cachedValues = {}
  if (cacheKey) {
    try {
      const cached = safeParseJson(localStorage.getItem(cacheKey), null)
      if (fields.length && cached?.definition === definition && cached.values &&
        fields.every(({ variable_key }) => Object.hasOwn(cached.values, variable_key) &&
          ['string', 'number'].includes(typeof cached.values[variable_key]))) {
        cachedValues = cached.values
      } else {
        localStorage.removeItem(cacheKey)
      }
    } catch {
      // Storage may be disabled for this browser or window.
    }
  }

  const hasSavedValues = fields.length > 0 && definitionKey(saved) === definition
  const hasCachedValues = Object.keys(cachedValues).length > 0
  const fillVariables = hasSavedValues
    ? saved
    : hasCachedValues ? fields.map((field) => ({ ...field, value: cachedValues[field.variable_key] })) : []

  return {
    ...variables,
    wait_variables: fields,
    fill_variables: fillVariables,
    need_fill_variable: fields.length > 0 && fillVariables.length === 0,
    variablesPending: hasSavedValues ? Boolean(variables.variablesPending) : hasCachedValues
  }
}

export function cacheChatVariables(cacheKey, fields, values) {
  if (!cacheKey) return
  try {
    localStorage.setItem(cacheKey, JSON.stringify({
      definition: definitionKey(fields),
      values: Object.fromEntries(values.map(({ variable_key, value }) => [variable_key, value ?? '']))
    }))
  } catch {
    // Keep the current session usable when storage is disabled or full.
  }
}
