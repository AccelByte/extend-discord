// Discord Account Linking JavaScript

document.addEventListener('DOMContentLoaded', function() {
    const optionsSection = document.getElementById('options-section');
    const registerForm = document.getElementById('register-form');
    const loginForm = document.getElementById('login-form');
    const loadingSection = document.getElementById('loading');

    const registerLinkForm = document.getElementById('register-link-form');
    const loginLinkForm = document.getElementById('login-link-form');

    const registerError = document.getElementById('register-error');
    const loginError = document.getElementById('login-error');

    const registerBtn = document.getElementById('register-btn');
    const loginBtn = document.getElementById('login-btn');
    const backFromRegister = document.getElementById('back-from-register');
    const backFromLogin = document.getElementById('back-from-login');

    // Show register form
    if (registerBtn) {
        registerBtn.addEventListener('click', function() {
            optionsSection.classList.add('hidden');
            registerForm.classList.remove('hidden');
            hideError(registerError);
        });
    }

    // Show login form
    if (loginBtn) {
        loginBtn.addEventListener('click', function() {
            optionsSection.classList.add('hidden');
            loginForm.classList.remove('hidden');
            hideError(loginError);
        });
    }

    // Back to options from register
    if (backFromRegister) {
        backFromRegister.addEventListener('click', function(e) {
            e.preventDefault();
            registerForm.classList.add('hidden');
            optionsSection.classList.remove('hidden');
            hideError(registerError);
        });
    }

    // Back to options from login
    if (backFromLogin) {
        backFromLogin.addEventListener('click', function(e) {
            e.preventDefault();
            loginForm.classList.add('hidden');
            optionsSection.classList.remove('hidden');
            hideError(loginError);
        });
    }

    // Register form submission
    if (registerLinkForm) {
        registerLinkForm.addEventListener('submit', function(e) {
            e.preventDefault();

            const email = document.getElementById('reg-email').value;
            const username = document.getElementById('reg-username').value;
            const password = document.getElementById('reg-password').value;
            const displayName = document.getElementById('reg-display-name').value;
            const country = document.getElementById('reg-country').value;
            const dateOfBirth = document.getElementById('reg-dob').value;

            if (!email || !username || !password || !country || !dateOfBirth) {
                showError(registerError, 'Please fill in all required fields.');
                return;
            }

            showLoading();

            fetch(basePath + '/link/api/register', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    email: email,
                    username: username,
                    password: password,
                    displayName: displayName,
                    country: country,
                    dateOfBirth: dateOfBirth,
                    linkingToken: linkingToken
                })
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    // Redirect to success page
                    window.location.href = basePath + '/link/success?discord_id=' +
                        encodeURIComponent(discordID) +
                        '&display_name=' + encodeURIComponent(data.displayName || username);
                } else {
                    hideLoading();
                    registerForm.classList.remove('hidden');
                    showError(registerError, data.message || 'Registration failed. Please try again.');
                }
            })
            .catch(error => {
                console.error('Error:', error);
                hideLoading();
                registerForm.classList.remove('hidden');
                showError(registerError, 'An error occurred. Please try again.');
            });
        });
    }

    // Login form submission
    if (loginLinkForm) {
        loginLinkForm.addEventListener('submit', function(e) {
            e.preventDefault();

            const username = document.getElementById('username').value;
            const password = document.getElementById('password').value;

            if (!username || !password) {
                showError(loginError, 'Please enter both username and password.');
                return;
            }

            showLoading();

            fetch(basePath + '/link/api/login', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    username: username,
                    password: password,
                    linkingToken: linkingToken
                })
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    // Redirect to success page
                    window.location.href = basePath + '/link/success?discord_id=' +
                        encodeURIComponent(discordID) +
                        '&display_name=' + encodeURIComponent(data.displayName || '');
                } else {
                    hideLoading();
                    loginForm.classList.remove('hidden');
                    showError(loginError, data.message || 'Invalid credentials or linking failed.');
                }
            })
            .catch(error => {
                console.error('Error:', error);
                hideLoading();
                loginForm.classList.remove('hidden');
                showError(loginError, 'An error occurred. Please try again.');
            });
        });
    }

    function showLoading() {
        if (optionsSection) optionsSection.classList.add('hidden');
        if (registerForm) registerForm.classList.add('hidden');
        if (loginForm) loginForm.classList.add('hidden');
        if (loadingSection) loadingSection.classList.remove('hidden');
    }

    function hideLoading() {
        if (loadingSection) loadingSection.classList.add('hidden');
    }

    function showError(element, message) {
        if (element) {
            element.textContent = message;
            element.classList.remove('hidden');
        }
    }

    function hideError(element) {
        if (element) {
            element.classList.add('hidden');
        }
    }
});
