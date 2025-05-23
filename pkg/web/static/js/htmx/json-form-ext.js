// Define a custom HTMX extension to handle nested JSON data

htmx.defineExtension('json-form', {
  onEvent: function (name, evt) {
    if (name === 'htmx:configRequest') {
      evt.detail.headers['Content-Type'] = 'application/json';
    }
  },

  encodeParameters: function(xhr, parameters, elt) {
    xhr.overrideMimeType('text/json');

    let data = {};

    // Get all of the inputs in the form and their values
    for (const [key,value] of parameters.entries()) {
      if (value === null || value === undefined) continue;

      // Handle array for selects with multiple values. Ex. models[]
      if (key.endsWith('[]')) {
        const arrayKey = key.slice(0, -2);
        data[arrayKey] = data[arrayKey] || [];
        data[arrayKey].push(value);
        continue;
      }

      if (key.includes('[')) {
        let schema = data;
        const parts = key.split(/[\[\]]+/).filter(Boolean);

        for (let i = 0; i < parts.length; i++) {
          const part = parts[i];
          if (!schema[part]) {
            schema[part] = !isNaN(parts[i + 1]) ? [] : {};
          }
          schema = schema[part];
        }
        const lastPart = parts[parts.length -1];
        schema[lastPart] = value;
        continue;
      }

      data[key] = value;

    }
    return JSON.stringify(data);
  }
})