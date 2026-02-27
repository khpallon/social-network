document.addEventListener("DOMContentLoaded", function () {
    var xhr = new XMLHttpRequest();

    xhr.open("GET", "../html/header.html", true);

    xhr.onreadystatechange = function () {
        if (xhr.readyState == 4 && xhr.status == 200) {
            document.getElementById("header-container").innerHTML = xhr.responseText;
            adjustButtonVisibility();
            document.getElementById('homebutton').addEventListener('click', homepage);
            document.getElementById('loginBtn').addEventListener('click', login);
            document.getElementById('registerBtn').addEventListener('click', register);
            document.getElementById('createPostBtn').addEventListener('click', createpost);
            document.getElementById('userProfileBtn').addEventListener('click', userprofile);
            document.getElementById('logoutBtn').addEventListener('click', logout);
            document.getElementById('groupAreaBtn').addEventListener('click', group);
            fetchNotifications()
            document.getElementById('notificationBell').addEventListener('click', showNotifications);
        }
    };
    xhr.send();
});

function homepage() {
    window.location.href = "/";
}
function createpost() {
    window.location.href = "../html/createpost.html";
}
function register() {
    window.location.href = "../html/register.html";
}
function login() {
    window.location.href = "../html/login.html";
}

function group() {
    window.location.href = "../html/groups.html";
}

function logout() {
    ``;
    var xhr = new XMLHttpRequest();
    xhr.open("POST", "/api/logout", true);
    xhr.onreadystatechange = function () {
        if (xhr.readyState == 4 && xhr.status == 200) {
            showErrorNotification("You have been logged out.");
            adjustButtonVisibility();
            window.location.reload()
        }
    };
    xhr.send();
}

function userprofile() {
    var xhr = new XMLHttpRequest();

    xhr.open("GET", "/api/currentuser", true);

    xhr.onreadystatechange = function () {
        if (xhr.readyState == 4 && xhr.status == 200) {
            var userId = parseInt(xhr.responseText);
            if (userId !== -1) {
                window.location.href = `../html/userprofile.html?userId=${userId}`;
            } else {
                showErrorNotification("not logged in");
            }
        }
    };

    xhr.send();
}
import { fetchNotifications, showErrorNotification, showNotifications } from './notifications.js';
import { adjustButtonVisibility } from './utils.js';