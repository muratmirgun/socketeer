/**
 * REST API Documentation Module
 * Handles rendering of REST endpoint documentation
 */

(function() {
    'use strict';

    let apiSpec = null;

    /**
     * Initialize REST documentation
     */
    function init(spec) {
        apiSpec = spec;
    }

    /**
     * Render REST endpoint documentation
     */
    function renderEndpoint(endpointId) {
        const parts = endpointId.replace('rest-', '').split('-');
        const method = parts.pop().toUpperCase();
        const path = '/' + parts.join('/').replace(/-/g, '/');

        const pathItem = apiSpec.openapi.paths[path];
        if (!pathItem) return '<div class="error">Endpoint not found</div>';

        const operation = pathItem[method.toLowerCase()];
        if (!operation) return '<div class="error">Operation not found</div>';

        return `
            <div class="endpoint-container">
                ${renderEndpointHeader(path, method, operation)}
                ${renderEndpointDescription(operation)}
                ${renderEndpointParameters(operation)}
                ${renderEndpointRequestBody(operation)}
                ${renderEndpointResponses(operation)}
                ${renderEndpointSecurity(operation)}
            </div>
        `;
    }

    /**
     * Render endpoint header
     */
    function renderEndpointHeader(path, method, operation) {
        const endpointId = `rest-${path.substring(1).replace(/\//g, '-')}-${method.toLowerCase()}`;
        
        return `
            <div class="endpoint-header">
                <div class="endpoint-title-row">
                    <span class="endpoint-method method-badge method-${method.toLowerCase()}">${method}</span>
                    <code class="endpoint-path">${escapeHtml(path)}</code>
                    <button class="btn-try-it" onclick="window.RESTPlayground.showPlayground('${endpointId}')">
                        Try it →
                    </button>
                </div>
                ${operation.summary ? `<h2 class="endpoint-summary">${escapeHtml(operation.summary)}</h2>` : ''}
                ${operation.tags ? `
                    <div class="endpoint-tags">
                        ${operation.tags.map(tag => `<span class="tag">${escapeHtml(tag)}</span>`).join('')}
                    </div>
                ` : ''}
                ${operation.deprecated ? '<span class="badge-deprecated">Deprecated</span>' : ''}
            </div>
        `;
    }

    /**
     * Render endpoint description
     */
    function renderEndpointDescription(operation) {
        if (!operation.description) return '';

        return `
            <div class="endpoint-section">
                <h3 class="section-title">Description</h3>
                <div class="section-content">
                    <p class="description">${escapeHtml(operation.description)}</p>
                </div>
            </div>
        `;
    }

    /**
     * Render endpoint parameters
     */
    function renderEndpointParameters(operation) {
        const parameters = operation.parameters || [];
        if (parameters.length === 0) return '';

        const groupedParams = {
            path: parameters.filter(p => p.in === 'path'),
            query: parameters.filter(p => p.in === 'query'),
            header: parameters.filter(p => p.in === 'header'),
            cookie: parameters.filter(p => p.in === 'cookie')
        };

        let html = '<div class="endpoint-section"><h3 class="section-title">Parameters</h3>';

        for (const [type, params] of Object.entries(groupedParams)) {
            if (params.length === 0) continue;

            html += `
                <div class="param-group">
                    <h4 class="param-group-title">${capitalize(type)} Parameters</h4>
                    <div class="param-list">
                        ${params.map(param => renderParameter(param)).join('')}
                    </div>
                </div>
            `;
        }

        html += '</div>';
        return html;
    }

    /**
     * Render single parameter
     */
    function renderParameter(param) {
        return `
            <div class="param-item">
                <div class="param-header">
                    <code class="param-name">${escapeHtml(param.name)}</code>
                    ${param.required ? '<span class="badge-required">required</span>' : '<span class="badge-optional">optional</span>'}
                    <span class="param-type">${getSchemaType(param.schema)}</span>
                </div>
                ${param.description ? `<p class="param-description">${escapeHtml(param.description)}</p>` : ''}
                ${param.schema?.enum ? `
                    <div class="param-enum">
                        <strong>Allowed values:</strong> ${param.schema.enum.map(v => `<code>${v}</code>`).join(', ')}
                    </div>
                ` : ''}
                ${param.example !== undefined ? `
                    <div class="param-example">
                        <strong>Example:</strong> <code>${JSON.stringify(param.example)}</code>
                    </div>
                ` : ''}
            </div>
        `;
    }

    /**
     * Render request body
     */
    function renderEndpointRequestBody(operation) {
        if (!operation.requestBody) return '';

        const content = operation.requestBody.content || {};
        const contentTypes = Object.keys(content);

        if (contentTypes.length === 0) return '';

        return `
            <div class="endpoint-section">
                <h3 class="section-title">Request Body</h3>
                ${operation.requestBody.description ? `<p class="description">${escapeHtml(operation.requestBody.description)}</p>` : ''}
                ${operation.requestBody.required ? '<span class="badge-required">required</span>' : ''}
                
                <div class="content-types">
                    ${contentTypes.map((ct, idx) => `
                        <button class="content-type-tab ${idx === 0 ? 'active' : ''}" 
                                data-content-type="${ct}"
                                onclick="window.RESTDocs.switchContentType(this)">
                            ${ct}
                        </button>
                    `).join('')}
                </div>

                ${contentTypes.map((ct, idx) => `
                    <div class="content-type-panel ${idx === 0 ? 'active' : ''}" data-content-type="${ct}">
                        ${renderSchema(content[ct].schema)}
                        ${content[ct].example ? `
                            <div class="example-section">
                                <h4 class="example-title">Example</h4>
                                <pre class="code-block"><code>${JSON.stringify(content[ct].example, null, 2)}</code></pre>
                            </div>
                        ` : ''}
                    </div>
                `).join('')}
            </div>
        `;
    }

    /**
     * Render responses
     */
    function renderEndpointResponses(operation) {
        if (!operation.responses) return '';

        const responses = Object.entries(operation.responses);
        if (responses.length === 0) return '';

        return `
            <div class="endpoint-section">
                <h3 class="section-title">Responses</h3>
                <div class="response-list">
                    ${responses.map(([code, response]) => renderResponse(code, response)).join('')}
                </div>
            </div>
        `;
    }

    /**
     * Render single response
     */
    function renderResponse(code, response) {
        const statusClass = getStatusClass(code);
        const content = response.content || {};
        const contentTypes = Object.keys(content);

        return `
            <div class="response-item">
                <div class="response-header">
                    <span class="response-code status-${statusClass}">${code}</span>
                    <span class="response-description">${escapeHtml(response.description || '')}</span>
                </div>
                
                ${contentTypes.length > 0 ? `
                    <div class="response-content">
                        ${contentTypes.map(ct => `
                            <div class="response-content-type">
                                <strong>${ct}</strong>
                                ${renderSchema(content[ct].schema)}
                                ${content[ct].example ? `
                                    <div class="example-section">
                                        <h5 class="example-title">Example</h5>
                                        <pre class="code-block"><code>${JSON.stringify(content[ct].example, null, 2)}</code></pre>
                                    </div>
                                ` : ''}
                            </div>
                        `).join('')}
                    </div>
                ` : ''}
            </div>
        `;
    }

    /**
     * Render security requirements
     */
    function renderEndpointSecurity(operation) {
        if (!operation.security || operation.security.length === 0) return '';

        return `
            <div class="endpoint-section">
                <h3 class="section-title">Security</h3>
                <div class="security-list">
                    ${operation.security.map(sec => {
                        const schemes = Object.keys(sec);
                        return schemes.map(scheme => `
                            <div class="security-item">
                                <code class="security-scheme">${escapeHtml(scheme)}</code>
                                ${sec[scheme].length > 0 ? `
                                    <span class="security-scopes">Scopes: ${sec[scheme].join(', ')}</span>
                                ` : ''}
                            </div>
                        `).join('');
                    }).join('')}
                </div>
            </div>
        `;
    }

    /**
     * Render JSON schema
     */
    function renderSchema(schema) {
        if (!schema) return '';

        // Handle $ref
        if (schema.$ref) {
            const refName = schema.$ref.split('/').pop();
            return `<div class="schema-ref">Reference: <code>${refName}</code></div>`;
        }

        return `
            <div class="schema-container">
                <pre class="code-block"><code>${JSON.stringify(schema, null, 2)}</code></pre>
            </div>
        `;
    }

    /**
     * Switch content type tab
     */
    function switchContentType(button) {
        const contentType = button.getAttribute('data-content-type');
        const container = button.closest('.endpoint-section');

        // Update tabs
        container.querySelectorAll('.content-type-tab').forEach(tab => {
            tab.classList.remove('active');
        });
        button.classList.add('active');

        // Update panels
        container.querySelectorAll('.content-type-panel').forEach(panel => {
            panel.classList.remove('active');
        });
        container.querySelector(`[data-content-type="${contentType}"].content-type-panel`)?.classList.add('active');
    }

    /**
     * Get schema type string
     */
    function getSchemaType(schema) {
        if (!schema) return 'any';
        if (schema.type) {
            if (schema.type === 'array' && schema.items) {
                return `array[${getSchemaType(schema.items)}]`;
            }
            return schema.type;
        }
        if (schema.$ref) {
            return schema.$ref.split('/').pop();
        }
        return 'object';
    }

    /**
     * Get status code class
     */
    function getStatusClass(code) {
        const num = parseInt(code);
        if (num >= 200 && num < 300) return 'success';
        if (num >= 300 && num < 400) return 'redirect';
        if (num >= 400 && num < 500) return 'client-error';
        if (num >= 500) return 'server-error';
        return 'default';
    }

    /**
     * Capitalize string
     */
    function capitalize(str) {
        return str.charAt(0).toUpperCase() + str.slice(1);
    }

    /**
     * Escape HTML
     */
    function escapeHtml(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    // Export
    window.RESTDocs = {
        init,
        renderEndpoint,
        switchContentType
    };
})();
