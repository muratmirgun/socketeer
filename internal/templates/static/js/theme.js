/**
 * Theme Management Module
 * Handles light/dark theme switching and persistence with system preference detection
 */

(function() {
    'use strict';

    const THEME_KEY = 'socketeer-theme';
    const THEME_PREFERENCE_KEY = 'socketeer-theme-preference'; // 'auto', 'light', or 'dark'
    const THEME_ATTR = 'data-theme';

    /**
     * Detect system theme preference
     * @returns {string} 'dark' or 'light'
     */
    function getSystemTheme() {
        if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
            return 'dark';
        }
        return 'light';
    }

    /**
     * Get the theme to apply based on user preference
     * @returns {string} 'dark' or 'light'
     */
    function getThemeToApply() {
        const preference = localStorage.getItem(THEME_PREFERENCE_KEY);
        
        if (preference === 'auto' || !preference) {
            return getSystemTheme();
        }
        
        return preference;
    }

    /**
     * Initialize theme on page load
     */
    function initTheme() {
        // Check if user has a saved preference
        const savedPreference = localStorage.getItem(THEME_PREFERENCE_KEY);
        
        // If no preference saved, default to auto (system preference)
        if (!savedPreference) {
            localStorage.setItem(THEME_PREFERENCE_KEY, 'auto');
        }
        
        const theme = getThemeToApply();
        applyTheme(theme);
        updateThemeIcon(theme);
        
        // Listen for system theme changes
        setupSystemThemeListener();
    }

    /**
     * Apply theme to document with smooth transition
     * @param {string} theme - 'dark' or 'light'
     */
    function applyTheme(theme) {
        // Add transition class for smooth theme switching
        document.documentElement.classList.add('theme-transitioning');
        
        // Apply theme
        document.documentElement.setAttribute(THEME_ATTR, theme);
        
        // Store the actual applied theme
        localStorage.setItem(THEME_KEY, theme);
        
        // Remove transition class after animation completes
        setTimeout(() => {
            document.documentElement.classList.remove('theme-transitioning');
        }, 300);
        
        // Dispatch custom event for other components
        window.dispatchEvent(new CustomEvent('themechange', { detail: { theme } }));
    }

    /**
     * Update theme toggle icon and title
     * @param {string} theme - 'dark' or 'light'
     */
    function updateThemeIcon(theme) {
        const icon = document.getElementById('theme-icon');
        const button = document.getElementById('theme-toggle');
        
        if (icon) {
            icon.textContent = theme === 'dark' ? '☀️' : '🌙';
        }
        
        if (button) {
            const preference = localStorage.getItem(THEME_PREFERENCE_KEY);
            const title = preference === 'auto' 
                ? `Theme: Auto (${theme})`
                : `Theme: ${theme.charAt(0).toUpperCase() + theme.slice(1)}`;
            button.setAttribute('title', title);
        }
    }

    /**
     * Toggle between light, dark, and auto themes
     */
    function toggleTheme() {
        const currentPreference = localStorage.getItem(THEME_PREFERENCE_KEY) || 'auto';
        let newPreference;
        
        // Cycle through: auto -> light -> dark -> auto
        if (currentPreference === 'auto') {
            newPreference = 'light';
        } else if (currentPreference === 'light') {
            newPreference = 'dark';
        } else {
            newPreference = 'auto';
        }
        
        localStorage.setItem(THEME_PREFERENCE_KEY, newPreference);
        
        // Add animation class to button
        const toggleBtn = document.getElementById('theme-toggle');
        if (toggleBtn) {
            toggleBtn.classList.add('changing');
            setTimeout(() => {
                toggleBtn.classList.remove('changing');
            }, 600);
        }
        
        const theme = getThemeToApply();
        applyTheme(theme);
        updateThemeIcon(theme);
    }

    /**
     * Set specific theme preference
     * @param {string} preference - 'auto', 'light', or 'dark'
     */
    function setThemePreference(preference) {
        if (!['auto', 'light', 'dark'].includes(preference)) {
            console.warn('Invalid theme preference:', preference);
            return;
        }
        
        localStorage.setItem(THEME_PREFERENCE_KEY, preference);
        
        const theme = getThemeToApply();
        applyTheme(theme);
        updateThemeIcon(theme);
    }

    /**
     * Setup listener for system theme changes
     */
    function setupSystemThemeListener() {
        if (window.matchMedia) {
            const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
            
            // Modern browsers
            if (mediaQuery.addEventListener) {
                mediaQuery.addEventListener('change', handleSystemThemeChange);
            } 
            // Older browsers
            else if (mediaQuery.addListener) {
                mediaQuery.addListener(handleSystemThemeChange);
            }
        }
    }

    /**
     * Handle system theme change
     */
    function handleSystemThemeChange() {
        const preference = localStorage.getItem(THEME_PREFERENCE_KEY);
        
        // Only react to system theme changes if preference is 'auto'
        if (preference === 'auto' || !preference) {
            const theme = getSystemTheme();
            applyTheme(theme);
            updateThemeIcon(theme);
        }
    }

    /**
     * Setup theme toggle button
     */
    function setupThemeToggle() {
        const toggleBtn = document.getElementById('theme-toggle');
        if (toggleBtn) {
            toggleBtn.addEventListener('click', toggleTheme);
            
            // Add keyboard support
            toggleBtn.addEventListener('keydown', function(e) {
                if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    toggleTheme();
                }
            });
        }
    }

    /**
     * Get current theme preference
     * @returns {string} 'auto', 'light', or 'dark'
     */
    function getThemePreference() {
        return localStorage.getItem(THEME_PREFERENCE_KEY) || 'auto';
    }

    /**
     * Get currently applied theme
     * @returns {string} 'dark' or 'light'
     */
    function getCurrentTheme() {
        return document.documentElement.getAttribute(THEME_ATTR) || 'light';
    }

    // Initialize on DOM ready
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function() {
            initTheme();
            setupThemeToggle();
        });
    } else {
        initTheme();
        setupThemeToggle();
    }

    // Export for external use
    window.ThemeManager = {
        toggle: toggleTheme,
        setPreference: setThemePreference,
        getPreference: getThemePreference,
        getCurrent: getCurrentTheme,
        getSystem: getSystemTheme
    };
})();
