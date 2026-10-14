(function() {
  let api
  const _ConfigIgnoreDeepKey_ = 'ignore-deep-key'
  const _FlagObject_ = 'obj'
  const _FlagArray_  = 'arr'
  const _FlagValue_  = 'val'

  htmx.defineExtension('form-json', {
    init: function(apiRef) {
      api = apiRef
    },

    onEvent: function(name, evt) {
      if (name === 'htmx:configRequest') {
        evt.detail.headers['Content-Type'] = 'application/json'
      }
    },

    encodeParameters: function(xhr, parameters, elt) {
      let object = {}
      xhr.overrideMimeType('text/json')

      for (const [key, value] of parameters.entries()) {
        const input = elt.querySelector(`[name="${key}"]`)
        
        // Skip empty values for inputs with the data-omit-empty attribute.
        if (input && input.dataset.omitEmpty !== undefined && value === '') {
          continue
        }

        // Send null for empty values on inputs with the data-null-empty attribute so
        // the server can clear the field (e.g. an unselected model).
        if (input && input.dataset.nullEmpty !== undefined && value === '') {
          object[key] = null
          continue
        }

        const transformedValue = input ? convertValue(input, value, input.type) : value
        if (Object.hasOwn(object, key)) {
          if (!Array.isArray(object[key])) {
            object[key] = [object[key]]
          }
          object[key].push(transformedValue)
        } else {
          object[key] = transformedValue
        }
      }

      // A multi-select with nothing selected sends no entries, so send an empty array
      // for it when it has data-null-empty so the server can clear the field.
      elt.querySelectorAll('select[multiple][data-null-empty]').forEach(function(select) {
        if (!Object.hasOwn(object, select.name)) {
          object[select.name] = []
        }
      })

      // FormData encodes values as strings, restore hx-vals/hx-vars with their initial types
      const vals = api.getExpressionVars(elt)
      Object.keys(object).forEach(function(key) {
        object[key] = Object.hasOwn(vals, key) ? vals[key] : object[key]
      })

      if(!api.hasAttribute(elt, _ConfigIgnoreDeepKey_)){
        const flagMap = getFlagMap(object)
        object = buildNestedObject(flagMap, object)
      }
      return (JSON.stringify(object))
    }
  })

  function convertValue(input, value, inputType) {
    // Check inputs for a data-json-type attribute and set the type.
    if (input?.dataset?.jsonType) {
      inputType = input.dataset.jsonType
    }

    if (inputType == 'number' || inputType == 'range') {
      return Array.isArray(value) ? value.map(Number) : Number(value)
    } else if (inputType === 'checkbox') {
      return (value && value !== 'on') ? value : true
    }

    if (inputType === 'object') {
      return JSON.parse(value)
    }

    // Remove newlines from a textarea to prevent errors when sending a JSON request.
    if (inputType === 'textarea' && input.dataset.noNewlines !== undefined) {
      return value.replace(/[\r\n]+/gm, ' ')
    }

    return value
  }

  function splitKey(key) {
    // Convert 'a.b[]'  to a.b[-1]
    // and     'a.b[c]' to ['a', 'b', 'c']
    return key.replace(/\[\s*\]/g, '[-1]').replace(/\]/g, '').split(/\[|\./)
  }

  function getFlagMap(map) {
    const flagMap = {}

    for (const key in map) {
        const parts = splitKey(key)
        parts.forEach((part, i) => {
            const path = parts.slice(0, i+1).join('.')
            const isLastPart = i === parts.length - 1
            const nextIsNumeric = !isLastPart && !isNaN(Number(parts[i + 1]))

            if (isLastPart) {
                    flagMap[path]= _FlagValue_
            } else {
                if (!flagMap.hasOwnProperty(path)) {
                    flagMap[path] = nextIsNumeric ? _FlagArray_ : _FlagObject_
                }else if(flagMap[path]===_FlagValue_ || !nextIsNumeric){
                    flagMap[path] = _FlagObject_
                }
            }
        })
    }

    return flagMap
  }

  function buildNestedObject(flagMap, map) {
      const out = {}

      for (const key in map) {
        const parts = splitKey(key)
        let current = out
        parts.forEach((part, i) => {
            const path = parts.slice(0, i + 1).join('.')
            const isLastPart = i === parts.length - 1

            if (isLastPart){
                if (flagMap[path] === _FlagObject_){
                    current[part] = { '': map[key] }
                } else if (part === '-1'){
                  const val = map[key]
                  Array.isArray(val) ? current.push(...val) : current.push(val)
                } else {
                  current[part] = map[key]
                }
            } else if(!current.hasOwnProperty(part)) {
                current[part] = flagMap[path] === _FlagArray_ ? [] : {}
            }

            current = current[part]
        })
      }
      return out
  }
})()