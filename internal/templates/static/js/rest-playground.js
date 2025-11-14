/**
 * REST Playground Module
 * Handles interactive REST API testing
 */

(function() {
    'use strict';

    let apiSpec = null;
    let currentEndpoint = null;
    let authTokens = {};

    /**
     * Initialize REST playground
     */
    function init(spec) {
        apiSpec = spec;
        loadAuthTokens();
    }

    /**
     * Show playground for a specific endpoint
     */
    function showPlayground(endpointId) {
        const parts = endpointId.replace('rest-', '').split('-');
        const method = parts.pop().toUpperCase();
        const path = '/' + parts.join('/').replace(/-/g, '/');

        const pathItem = apiSpec.openapi.paths[path];
        if (!pathItem) return;

        const operation = pathItem[method.toLowerCase()];
        if (!operation) return;

        currentEndpoint = {
            path,
            method,
            operation
        };

        renderPlayground();
    }

    /**
     * Render the playground interface
     */
    function renderPlayground() {
        const contentBody = document.getElementById('content-body');
        if (!contentBody) return;

        contentBody.innerHTML = `
            <div class="playground-container">
                ${renderPlaygroundHeader()}
                ${renderRequestForm()}
                ${renderResponseDisplay()}
                ${renderHistoryPanel()}
            </div>
        `;

        // Initialize form handlers
        initializeFormHandlers();
        
        // Load history
        loadHistory();
    }

    /**
     * Render playground header
     */
    function renderPlaygroundHeader() {
        const { path, method, operation } = currentEndpoint;

        return `
            <div class="playground-header">
                <div class="playground-title-row">
                    <span class="endpoint-method method-badge method-${method.toLowerCase()}">${method}</span>
                    <code class="endpoint-path">${escapeHtml(path)}</code>
                    <button class="btn-back" onclick="window.RESTPlayground.closePlayground()">
                        ← Back to Docs
                    </button>
                </div>
                ${operation.summary ? `<h2 class="playground-summary">${escapeHtml(operation.summary)}</h2>` : ''}
            </div>
        `;
    }

    /**
     * Render request form
     */
    function renderRequestForm() {
        const { operation } = currentEndpoint;

        return `
            <div class="playground-section">
                <h3 class="section-title">Request</h3>
                
                ${renderURLInput()}
                ${renderParametersForm(operation)}
                ${renderHeadersForm(operation)}
                ${renderBodyEditor(operation)}
                ${renderAuthSection()}
                
                <div class="form-actions">
                    <button class="btn-primary btn-send" id="btn-send-request">
                        Send Request
                    </button>
                    <button class="btn-secondary" id="btn-clear-form">
                        Clear
                    </button>
                </div>
            </div>
        `;
    }

    /**
     * Render URL input
     */
    function renderURLInput() {
        const { path } = currentEndpoint;
        const servers = apiSpec.openapi.servers || [];
        const defaultServer = servers.length > 0 ? servers[0].url : 'http://localhost:8080';

        return `
            <div class="form-group">
                <label class="form-label">Request URL</label>
                <div class="url-input-group">
                    <select class="form-select server-select" id="server-select">
                        ${servers.map((server, idx) => `
                            <option value="${escapeHtml(server.url)}" ${idx === 0 ? 'selected' : ''}>
                                ${escapeHtml(server.description || server.url)}
                            </option>
                        `).join('')}
                        <option value="custom">Custom URL...</option>
                    </select>
                    <input 
                        type="text" 
                        class="form-input url-path-input" 
                        id="url-path-input"
                        value="${escapeHtml(path)}"
                        placeholder="/api/endpoint"
                    />
                </div>
                <div class="form-hint">
                    Full URL: <code id="full-url-display">${escapeHtml(defaultServer + path)}</code>
                </div>
            </div>
        `;
    }

    /**
     * Render parameters form
     */
    function renderParametersForm(operation) {
        const parameters = operation.parameters || [];
        if (parameters.length === 0) return '';

        const groupedParams = {
            path: parameters.filter(p => p.in === 'path'),
            query: parameters.filter(p => p.in === 'query'),
            header: parameters.filter(p => p.in === 'header'),
            cookie: parameters.filter(p => p.in === 'cookie')
        };

        let html = '<div class="form-group"><label class="form-label">Parameters</label>';

        for (const [type, params] of Object.entries(groupedParams)) {
            if (params.length === 0) continue;

            html += `
                <div class="param-group-form">
                    <h4 class="param-group-title-form">${capitalize(type)} Parameters</h4>
                    ${params.map(param => renderParameterInput(param, type)).join('')}
                </div>
            `;
        }

        html += '</div>';
        return html;
    }

    /**
     * Render single parameter input
     */
    function renderParameterInput(param, type) {
        const inputId = `param-${type}-${param.name}`;
        const schemaType = getSchemaType(param.schema);
        const example = param.example !== undefined ? param.example : (param.schema?.example || '');

        return `
            <div class="param-input-row">
                <div class="param-input-header">
                    <label class="param-label" for="${inputId}">
                        ${escapeHtml(param.name)}
                        ${param.required ? '<span class="badge-required">required</span>' : ''}
                    </label>
                    <span class="param-type-hint">${schemaType}</span>
                </div>
                ${param.description ? `<p class="param-hint">${escapeHtml(param.description)}</p>` : ''}
                ${renderInputField(inputId, param, schemaType, example)}
            </div>
        `;
    }

    /**
     * Render input field based on schema type
     */
    function renderInputField(inputId, param, schemaType, example) {
        if (param.schema?.enum) {
            return `
                <select class="form-input" id="${inputId}" data-param-name="${param.name}" data-param-in="${param.in}">
                    <option value="">Select...</option>
                    ${param.schema.enum.map(value => `
                        <option value="${escapeHtml(String(value))}">${escapeHtml(String(value))}</option>
                    `).join('')}
                </select>
            `;
        }

        if (schemaType === 'boolean') {
            return `
                <select class="form-input" id="${inputId}" data-param-name="${param.name}" data-param-in="${param.in}">
                    <option value="">Select...</option>
                    <option value="true">true</option>
                    <option value="false">false</option>
                </select>
            `;
        }

        const inputType = schemaType === 'integer' || schemaType === 'number' ? 'number' : 'text';
        const placeholder = example ? String(example) : `Enter ${param.name}`;

        return `
            <input 
                type="${inputType}" 
                class="form-input" 
                id="${inputId}"
                data-param-name="${param.name}"
                data-param-in="${param.in}"
                placeholder="${escapeHtml(placeholder)}"
                ${param.required ? 'required' : ''}
            />
        `;
    }

    /**
     * Render headers form
     */
    function renderHeadersForm(operation) {
        return `
            <div class="form-group">
                <label class="form-label">Custom Headers</label>
                <div id="headers-container">
                    <div class="header-row">
                        <input type="text" class="form-input header-name" placeholder="Header name" />
                        <input type="text" class="form-input header-value" placeholder="Header value" />
                        <button class="btn-icon btn-remove-header" title="Remove header">✕</button>
                    </div>
                </div>
                <button class="btn-secondary btn-sm" id="btn-add-header">+ Add Header</button>
            </div>
        `;
    }

    /**
     * Render request body editor
     */
    function renderBodyEditor(operation) {
        if (!operation.requestBody) return '';

        const content = operation.requestBody.content || {};
        const contentTypes = Object.keys(content);
        if (contentTypes.length === 0) return '';

        const defaultContentType = contentTypes[0];
        const example = content[defaultContentType]?.example;

        return `
            <div class="form-group">
                <label class="form-label">
                    Request Body
                    ${operation.requestBody.required ? '<span class="badge-required">required</span>' : ''}
                </label>
                <div class="body-editor-header">
                    <select class="form-select" id="content-type-select">
                        ${contentTypes.map(ct => `
                            <option value="${escapeHtml(ct)}">${escapeHtml(ct)}</option>
                        `).join('')}
                    </select>
                    <button class="btn-secondary btn-sm" id="btn-format-json">Format JSON</button>
                    <button class="btn-secondary btn-sm" id="btn-example-body">Use Example</button>
                </div>
                <textarea 
                    class="form-textarea body-editor" 
                    id="body-editor"
                    rows="10"
                    placeholder="Enter request body..."
                >${example ? JSON.stringify(example, null, 2) : ''}</textarea>
                <div class="form-hint" id="body-validation-hint"></div>
            </div>
        `;
    }

    /**
     * Render authentication section
     */
    function renderAuthSection() {
        const securitySchemes = apiSpec.openapi.components?.securitySchemes || {};
        const schemes = Object.keys(securitySchemes);

        if (schemes.length === 0) return '';

        return `
            <div class="form-group">
                <label class="form-label">Authentication</label>
                <select class="form-select" id="auth-scheme-select">
                    <option value="">No Authentication</option>
                    ${schemes.map(scheme => `
                        <option value="${escapeHtml(scheme)}">${escapeHtml(scheme)}</option>
                    `).join('')}
                </select>
                <div id="auth-input-container"></div>
            </div>
        `;
    }

    /**
     * Render response display
     */
    function renderResponseDisplay() {
        return `
            <div class="playground-section" id="response-section" style="display: none;">
                <h3 class="section-title">Response</h3>
                
                <div class="response-status-bar" id="response-status-bar">
                    <span class="response-status" id="response-status"></span>
                    <span class="response-time" id="response-time"></span>
                    <span class="response-size" id="response-size"></span>
                </div>

                <div class="response-tabs">
                    <button class="response-tab active" data-tab="body" onclick="window.RESTPlayground.switchResponseTab('body')">
                        Body
                    </button>
                    <button class="response-tab" data-tab="headers" onclick="window.RESTPlayground.switchResponseTab('headers')">
                        Headers
                    </button>
                </div>

                <div class="response-content">
                    <div class="response-tab-content active" id="response-body-tab">
                        <pre class="code-block"><code id="response-body"></code></pre>
                    </div>
                    <div class="response-tab-content" id="response-headers-tab">
                        <div id="response-headers-list"></div>
                    </div>
                </div>
            </div>
        `;
    }

    /**
     * Render history panel
     */
    function renderHistoryPanel() {
        return `
            <div class="playground-section">
                <div class="section-header-row">
                    <h3 class="section-title">Request History</h3>
                    <button class="btn-secondary btn-sm" id="btn-clear-history">Clear History</button>
                </div>
                
                <div class="history-search">
                    <input 
                        type="text" 
                        class="form-input" 
                        id="history-search-input"
                        placeholder="Search history..."
                    />
                </div>

                <div class="history-list" id="history-list">
                    <div class="history-empty">No requests yet. Send a request to see it here.</div>
                </div>
            </div>
        `;
    }

    /**
     * Initialize form handlers
     */
    function initializeFormHandlers() {
        // Send request button
        const btnSend = document.getElementById('btn-send-request');
        if (btnSend) {
            btnSend.addEventListener('click', sendRequest);
        }

        // Clear form button
        const btnClear = document.getElementById('btn-clear-form');
        if (btnClear) {
            btnClear.addEventListener('click', clearForm);
        }

        // Server select
        const serverSelect = document.getElementById('server-select');
        if (serverSelect) {
            serverSelect.addEventListener('change', updateFullURL);
        }

        // URL path input
        const urlPathInput = document.getElementById('url-path-input');
        if (urlPathInput) {
            urlPathInput.addEventListener('input', updateFullURL);
        }

        // Add header button
        const btnAddHeader = document.getElementById('btn-add-header');
        if (btnAddHeader) {
            btnAddHeader.addEventListener('click', addHeaderRow);
        }

        // Format JSON button
        const btnFormatJSON = document.getElementById('btn-format-json');
        if (btnFormatJSON) {
            btnFormatJSON.addEventListener('click', formatJSON);
        }

        // Example body button
        const btnExampleBody = document.getElementById('btn-example-body');
        if (btnExampleBody) {
            btnExampleBody.addEventListener('click', useExampleBody);
        }

        // Auth scheme select
        const authSchemeSelect = document.getElementById('auth-scheme-select');
        if (authSchemeSelect) {
            authSchemeSelect.addEventListener('change', handleAuthSchemeChange);
        }

        // Clear history button
        const btnClearHistory = document.getElementById('btn-clear-history');
        if (btnClearHistory) {
            btnClearHistory.addEventListener('click', clearHistory);
        }

        // History search
        const historySearchInput = document.getElementById('history-search-input');
        if (historySearchInput) {
            historySearchInput.addEventListener('input', filterHistory);
        }

        // Initialize remove header buttons
        initializeRemoveHeaderButtons();

        // Update full URL on load
        updateFullURL();
    }

    /**
     * Update full URL display
     */
    function updateFullURL() {
        const serverSelect = document.getElementById('server-select');
        const urlPathInput = document.getElementById('url-path-input');
        const fullURLDisplay = document.getElementById('full-url-display');

        if (!serverSelect || !urlPathInput || !fullURLDisplay) return;

        let serverURL = serverSelect.value;
        if (serverURL === 'custom') {
            serverURL = prompt('Enter custom server URL:', 'http://localhost:8080') || 'http://localhost:8080';
            const option = document.createElement('option');
            option.value = serverURL;
            option.textContent = serverURL;
            option.selected = true;
            serverSelect.insertBefore(option, serverSelect.lastElementChild);
        }

        const path = urlPathInput.value;
        const fullURL = serverURL + path;
        fullURLDisplay.textContent = fullURL;
    }

    /**
     * Add header row
     */
    function addHeaderRow() {
        const container = document.getElementById('headers-container');
        if (!container) return;

        const row = document.createElement('div');
        row.className = 'header-row';
        row.innerHTML = `
            <input type="text" class="form-input header-name" placeholder="Header name" />
            <input type="text" class="form-input header-value" placeholder="Header value" />
            <button class="btn-icon btn-remove-header" title="Remove header">✕</button>
        `;

        container.appendChild(row);
        initializeRemoveHeaderButtons();
    }

    /**
     * Initialize remove header buttons
     */
    function initializeRemoveHeaderButtons() {
        const buttons = document.querySelectorAll('.btn-remove-header');
        buttons.forEach(button => {
            button.onclick = function() {
                const row = this.closest('.header-row');
                if (row) row.remove();
            };
        });
    }

    /**
     * Format JSON in body editor
     */
    function formatJSON() {
        const bodyEditor = document.getElementById('body-editor');
        if (!bodyEditor) return;

        try {
            const json = JSON.parse(bodyEditor.value);
            bodyEditor.value = JSON.stringify(json, null, 2);
            showBodyValidation('Valid JSON', 'success');
        } catch (e) {
            showBodyValidation('Invalid JSON: ' + e.message, 'error');
        }
    }

    /**
     * Use example body
     */
    function useExampleBody() {
        const { operation } = currentEndpoint;
        const contentTypeSelect = document.getElementById('content-type-select');
        const bodyEditor = document.getElementById('body-editor');

        if (!contentTypeSelect || !bodyEditor) return;

        const contentType = contentTypeSelect.value;
        const content = operation.requestBody?.content?.[contentType];
        const example = content?.example;

        if (example) {
            bodyEditor.value = JSON.stringify(example, null, 2);
            showBodyValidation('Example loaded', 'success');
        } else {
            showBodyValidation('No example available', 'info');
        }
    }

    /**
     * Show body validation message
     */
    function showBodyValidation(message, type) {
        const hint = document.getElementById('body-validation-hint');
        if (!hint) return;

        hint.textContent = message;
        hint.className = 'form-hint validation-' + type;

        setTimeout(() => {
            hint.textContent = '';
            hint.className = 'form-hint';
        }, 3000);
    }

    /**
     * Handle auth scheme change
     */
    function handleAuthSchemeChange() {
        const authSchemeSelect = document.getElementById('auth-scheme-select');
        const authInputContainer = document.getElementById('auth-input-container');

        if (!authSchemeSelect || !authInputContainer) return;

        const scheme = authSchemeSelect.value;
        if (!scheme) {
            authInputContainer.innerHTML = '';
            return;
        }

        const securityScheme = apiSpec.openapi.components?.securitySchemes?.[scheme];
        if (!securityScheme) return;

        const savedToken = authTokens[scheme] || '';

        let html = '';
        if (securityScheme.type === 'http') {
            if (securityScheme.scheme === 'bearer') {
                html = `
                    <div class="auth-input-group">
                        <label class="form-label">Bearer Token</label>
                        <input 
                            type="text" 
                            class="form-input" 
                            id="auth-token-input"
                            placeholder="Enter bearer token"
                            value="${escapeHtml(savedToken)}"
                        />
                    </div>
                `;
            } else if (securityScheme.scheme === 'basic') {
                html = `
                    <div class="auth-input-group">
                        <label class="form-label">Username</label>
                        <input type="text" class="form-input" id="auth-username-input" placeholder="Username" />
                        <label class="form-label">Password</label>
                        <input type="password" class="form-input" id="auth-password-input" placeholder="Password" />
                    </div>
                `;
            }
        } else if (securityScheme.type === 'apiKey') {
            html = `
                <div class="auth-input-group">
                    <label class="form-label">API Key (${securityScheme.in}: ${securityScheme.name})</label>
                    <input 
                        type="text" 
                        class="form-input" 
                        id="auth-token-input"
                        placeholder="Enter API key"
                        value="${escapeHtml(savedToken)}"
                    />
                </div>
            `;
        }

        authInputContainer.innerHTML = html;
    }

    /**
     * Send request
     */
    async function sendRequest() {
        const btnSend = document.getElementById('btn-send-request');
        if (!btnSend) return;

        // Disable button
        btnSend.disabled = true;
        btnSend.textContent = 'Sending...';

        try {
            // Build request
            const request = buildRequest();

            // Send to playground API
            const response = await fetch('/api/playground/rest', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(request)
            });

            const result = await response.json();

            // Display response
            displayResponse(result);

            // Reload history
            loadHistory();

        } catch (error) {
            displayError(error.message);
        } finally {
            // Re-enable button
            btnSend.disabled = false;
            btnSend.textContent = 'Send Request';
        }
    }

    /**
     * Build request from form
     */
    function buildRequest() {
        const { method } = currentEndpoint;
        const fullURLDisplay = document.getElementById('full-url-display');
        const url = fullURLDisplay ? fullURLDisplay.textContent : '';

        // Collect headers
        const headers = {};
        const headerRows = document.querySelectorAll('.header-row');
        headerRows.forEach(row => {
            const nameInput = row.querySelector('.header-name');
            const valueInput = row.querySelector('.header-value');
            if (nameInput && valueInput && nameInput.value && valueInput.value) {
                headers[nameInput.value] = valueInput.value;
            }
        });

        // Add auth headers
        addAuthHeaders(headers);

        // Collect body
        let body = null;
        const bodyEditor = document.getElementById('body-editor');
        if (bodyEditor && bodyEditor.value.trim()) {
            try {
                body = JSON.parse(bodyEditor.value);
            } catch (e) {
                throw new Error('Invalid JSON in request body');
            }
        }

        // Build URL with parameters
        let finalURL = url;
        const params = collectParameters();
        
        // Replace path parameters
        for (const [name, value] of Object.entries(params.path)) {
            finalURL = finalURL.replace(`{${name}}`, encodeURIComponent(value));
        }

        // Add query parameters
        if (Object.keys(params.query).length > 0) {
            const queryString = new URLSearchParams(params.query).toString();
            finalURL += (finalURL.includes('?') ? '&' : '?') + queryString;
        }

        // Add cookie parameters to headers
        if (Object.keys(params.cookie).length > 0) {
            const cookies = Object.entries(params.cookie)
                .map(([name, value]) => `${name}=${value}`)
                .join('; ');
            headers['Cookie'] = cookies;
        }

        return {
            method,
            url: finalURL,
            headers,
            body
        };
    }

    /**
     * Collect parameters from form
     */
    function collectParameters() {
        const params = {
            path: {},
            query: {},
            header: {},
            cookie: {}
        };

        const inputs = document.querySelectorAll('[data-param-name]');
        inputs.forEach(input => {
            const name = input.getAttribute('data-param-name');
            const paramIn = input.getAttribute('data-param-in');
            const value = input.value;

            if (value) {
                if (paramIn === 'header') {
                    // Headers are handled separately
                } else {
                    params[paramIn][name] = value;
                }
            }
        });

        return params;
    }

    /**
     * Add authentication headers
     */
    function addAuthHeaders(headers) {
        const authSchemeSelect = document.getElementById('auth-scheme-select');
        if (!authSchemeSelect || !authSchemeSelect.value) return;

        const scheme = authSchemeSelect.value;
        const securityScheme = apiSpec.openapi.components?.securitySchemes?.[scheme];
        if (!securityScheme) return;

        if (securityScheme.type === 'http') {
            if (securityScheme.scheme === 'bearer') {
                const tokenInput = document.getElementById('auth-token-input');
                if (tokenInput && tokenInput.value) {
                    headers['Authorization'] = `Bearer ${tokenInput.value}`;
                    saveAuthToken(scheme, tokenInput.value);
                }
            } else if (securityScheme.scheme === 'basic') {
                const usernameInput = document.getElementById('auth-username-input');
                const passwordInput = document.getElementById('auth-password-input');
                if (usernameInput && passwordInput && usernameInput.value && passwordInput.value) {
                    const credentials = btoa(`${usernameInput.value}:${passwordInput.value}`);
                    headers['Authorization'] = `Basic ${credentials}`;
                }
            }
        } else if (securityScheme.type === 'apiKey') {
            const tokenInput = document.getElementById('auth-token-input');
            if (tokenInput && tokenInput.value) {
                if (securityScheme.in === 'header') {
                    headers[securityScheme.name] = tokenInput.value;
                } else if (securityScheme.in === 'query') {
                    // Query params are handled in buildRequest
                }
                saveAuthToken(scheme, tokenInput.value);
            }
        }
    }

    /**
     * Display response
     */
    function displayResponse(response) {
        const responseSection = document.getElementById('response-section');
        if (responseSection) {
            responseSection.style.display = 'block';
        }

        // Display status
        const statusElement = document.getElementById('response-status');
        if (statusElement) {
            const statusClass = getStatusClass(response.status);
            statusElement.innerHTML = `
                <span class="status-badge status-${statusClass}">${response.status}</span>
                <span class="status-text">${escapeHtml(response.statusText)}</span>
            `;
        }

        // Display timing
        const timeElement = document.getElementById('response-time');
        if (timeElement && response.timing) {
            timeElement.textContent = `${response.timing.duration}ms`;
        }

        // Display size
        const sizeElement = document.getElementById('response-size');
        if (sizeElement && response.size) {
            sizeElement.textContent = formatBytes(response.size);
        }

        // Display body
        const bodyElement = document.getElementById('response-body');
        if (bodyElement) {
            if (response.error) {
                bodyElement.textContent = `Error: ${response.error}`;
                bodyElement.parentElement.classList.add('error-response');
            } else {
                bodyElement.textContent = response.bodyRaw || JSON.stringify(response.body, null, 2);
                bodyElement.parentElement.classList.remove('error-response');
                
                // Apply syntax highlighting
                highlightJSON(bodyElement);
            }
        }

        // Display headers
        displayResponseHeaders(response.headers);

        // Scroll to response
        responseSection.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }

    /**
     * Display response headers
     */
    function displayResponseHeaders(headers) {
        const headersList = document.getElementById('response-headers-list');
        if (!headersList || !headers) return;

        let html = '<div class="headers-table">';
        for (const [name, values] of Object.entries(headers)) {
            const valueArray = Array.isArray(values) ? values : [values];
            html += `
                <div class="header-row-display">
                    <div class="header-name-display">${escapeHtml(name)}</div>
                    <div class="header-value-display">${escapeHtml(valueArray.join(', '))}</div>
                </div>
            `;
        }
        html += '</div>';

        headersList.innerHTML = html;
    }

    /**
     * Display error
     */
    function displayError(message) {
        const responseSection = document.getElementById('response-section');
        if (responseSection) {
            responseSection.style.display = 'block';
        }

        const bodyElement = document.getElementById('response-body');
        if (bodyElement) {
            bodyElement.textContent = `Error: ${message}`;
            bodyElement.parentElement.classList.add('error-response');
        }

        responseSection.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }

    /**
     * Switch response tab
     */
    function switchResponseTab(tabName) {
        // Update tab buttons
        const tabs = document.querySelectorAll('.response-tab');
        tabs.forEach(tab => {
            if (tab.getAttribute('data-tab') === tabName) {
                tab.classList.add('active');
            } else {
                tab.classList.remove('active');
            }
        });

        // Update tab content
        const contents = document.querySelectorAll('.response-tab-content');
        contents.forEach(content => {
            if (content.id === `response-${tabName}-tab`) {
                content.classList.add('active');
            } else {
                content.classList.remove('active');
            }
        });
    }

    /**
     * Load history
     */
    async function loadHistory() {
        try {
            const response = await fetch('/api/playground/history');
            const data = await response.json();

            displayHistory(data.entries || []);
        } catch (error) {
            console.error('Failed to load history:', error);
        }
    }

    /**
     * Display history
     */
    function displayHistory(entries) {
        const historyList = document.getElementById('history-list');
        if (!historyList) return;

        if (entries.length === 0) {
            historyList.innerHTML = '<div class="history-empty">No requests yet. Send a request to see it here.</div>';
            return;
        }

        let html = '';
        entries.reverse().forEach(entry => {
            const statusClass = getStatusClass(entry.response?.status || 0);
            const timestamp = new Date(entry.timestamp).toLocaleString();

            html += `
                <div class="history-item" data-entry-id="${entry.id}">
                    <div class="history-item-header">
                        <span class="history-method method-badge method-${entry.request.method.toLowerCase()}">
                            ${entry.request.method}
                        </span>
                        <span class="history-url">${escapeHtml(entry.request.url)}</span>
                        ${entry.response ? `
                            <span class="history-status status-badge status-${statusClass}">
                                ${entry.response.status}
                            </span>
                        ` : ''}
                    </div>
                    <div class="history-item-meta">
                        <span class="history-time">${timestamp}</span>
                        ${entry.response?.timing ? `
                            <span class="history-duration">${entry.response.timing.duration}ms</span>
                        ` : ''}
                    </div>
                    <div class="history-item-actions">
                        <button class="btn-link" onclick="window.RESTPlayground.replayRequest('${entry.id}')">
                            Replay
                        </button>
                    </div>
                </div>
            `;
        });

        historyList.innerHTML = html;
    }

    /**
     * Replay request from history
     */
    async function replayRequest(entryId) {
        try {
            const response = await fetch(`/api/playground/history/${entryId}`);
            const entry = await response.json();

            if (!entry || !entry.request) return;

            // Populate form with request data
            populateFormFromRequest(entry.request);

            // Scroll to top
            window.scrollTo({ top: 0, behavior: 'smooth' });

        } catch (error) {
            console.error('Failed to replay request:', error);
        }
    }

    /**
     * Populate form from request
     */
    function populateFormFromRequest(request) {
        // Set URL
        const urlPathInput = document.getElementById('url-path-input');
        if (urlPathInput) {
            try {
                const url = new URL(request.url);
                urlPathInput.value = url.pathname + url.search;
                updateFullURL();
            } catch (e) {
                // Invalid URL
            }
        }

        // Set headers
        const headersContainer = document.getElementById('headers-container');
        if (headersContainer && request.headers) {
            headersContainer.innerHTML = '';
            for (const [name, value] of Object.entries(request.headers)) {
                const row = document.createElement('div');
                row.className = 'header-row';
                row.innerHTML = `
                    <input type="text" class="form-input header-name" value="${escapeHtml(name)}" />
                    <input type="text" class="form-input header-value" value="${escapeHtml(value)}" />
                    <button class="btn-icon btn-remove-header" title="Remove header">✕</button>
                `;
                headersContainer.appendChild(row);
            }
            initializeRemoveHeaderButtons();
        }

        // Set body
        const bodyEditor = document.getElementById('body-editor');
        if (bodyEditor && request.body) {
            bodyEditor.value = JSON.stringify(request.body, null, 2);
        }
    }

    /**
     * Clear form
     */
    function clearForm() {
        // Clear parameters
        const inputs = document.querySelectorAll('[data-param-name]');
        inputs.forEach(input => {
            input.value = '';
        });

        // Clear headers
        const headersContainer = document.getElementById('headers-container');
        if (headersContainer) {
            headersContainer.innerHTML = `
                <div class="header-row">
                    <input type="text" class="form-input header-name" placeholder="Header name" />
                    <input type="text" class="form-input header-value" placeholder="Header value" />
                    <button class="btn-icon btn-remove-header" title="Remove header">✕</button>
                </div>
            `;
            initializeRemoveHeaderButtons();
        }

        // Clear body
        const bodyEditor = document.getElementById('body-editor');
        if (bodyEditor) {
            bodyEditor.value = '';
        }

        // Clear auth
        const authSchemeSelect = document.getElementById('auth-scheme-select');
        if (authSchemeSelect) {
            authSchemeSelect.value = '';
            handleAuthSchemeChange();
        }
    }

    /**
     * Clear history
     */
    async function clearHistory() {
        if (!confirm('Are you sure you want to clear all history?')) return;

        try {
            await fetch('/api/playground/history', {
                method: 'DELETE'
            });

            loadHistory();
        } catch (error) {
            console.error('Failed to clear history:', error);
        }
    }

    /**
     * Filter history
     */
    function filterHistory() {
        const searchInput = document.getElementById('history-search-input');
        if (!searchInput) return;

        const query = searchInput.value.toLowerCase();
        const items = document.querySelectorAll('.history-item');

        items.forEach(item => {
            const text = item.textContent.toLowerCase();
            if (text.includes(query)) {
                item.style.display = '';
            } else {
                item.style.display = 'none';
            }
        });
    }

    /**
     * Close playground
     */
    function closePlayground() {
        if (currentEndpoint) {
            const endpointId = `rest-${currentEndpoint.path.substring(1).replace(/\//g, '-')}-${currentEndpoint.method.toLowerCase()}`;
            window.ContentManager.showEndpoint(endpointId);
        }
    }

    /**
     * Save auth token
     */
    function saveAuthToken(scheme, token) {
        authTokens[scheme] = token;
        sessionStorage.setItem('socketeer_auth_tokens', JSON.stringify(authTokens));
    }

    /**
     * Load auth tokens
     */
    function loadAuthTokens() {
        try {
            const stored = sessionStorage.getItem('socketeer_auth_tokens');
            if (stored) {
                authTokens = JSON.parse(stored);
            }
        } catch (e) {
            authTokens = {};
        }
    }

    /**
     * Helper functions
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

    function getStatusClass(code) {
        const num = parseInt(code);
        if (num >= 200 && num < 300) return 'success';
        if (num >= 300 && num < 400) return 'redirect';
        if (num >= 400 && num < 500) return 'client-error';
        if (num >= 500) return 'server-error';
        return 'default';
    }

    function capitalize(str) {
        return str.charAt(0).toUpperCase() + str.slice(1);
    }

    function escapeHtml(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    function formatBytes(bytes) {
        if (bytes === 0) return '0 Bytes';
        const k = 1024;
        const sizes = ['Bytes', 'KB', 'MB', 'GB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
    }

    function highlightJSON(element) {
        const text = element.textContent;
        
        try {
            JSON.parse(text);
            
            const highlighted = text
                .replace(/("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?)/g, function(match) {
                    if (/:$/.test(match)) {
                        return `<span class="json-key">${match}</span>`;
                    } else {
                        return `<span class="json-string">${match}</span>`;
                    }
                })
                .replace(/\b(true|false|null)\b/g, '<span class="json-boolean">$1</span>')
                .replace(/\b(-?\d+\.?\d*)\b/g, '<span class="json-number">$1</span>');
            
            element.innerHTML = highlighted;
        } catch (e) {
            // Not valid JSON, leave as is
        }
    }

    // Export
    window.RESTPlayground = {
        init,
        showPlayground,
        switchResponseTab,
        replayRequest,
        closePlayground
    };
})();
