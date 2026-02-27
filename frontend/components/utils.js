export function adjustButtonVisibility() {
    var xhr = new XMLHttpRequest();
    xhr.open("GET", "/api/currentuser", true);
    xhr.onreadystatechange = function () {
        if (xhr.readyState == 4 && xhr.status == 200) {
            var userId = parseInt(xhr.responseText);
            var loggedIn = userId !== -1;
            document.getElementById('loginBtn').style.display = loggedIn ? 'none' : 'block';
            document.getElementById('registerBtn').style.display = loggedIn ? 'none' : 'block';
            document.getElementById('createPostBtn').style.display = loggedIn ? 'block' : 'none';
            document.getElementById('userProfileBtn').style.display = loggedIn ? 'block' : 'none';
            document.getElementById('logoutBtn').style.display = loggedIn ? 'block' : 'none';
            document.getElementById('groupAreaBtn').style.display = loggedIn ? 'block' : 'none';
        }
    };
    xhr.send();
}

export function formatDOB(unixTimestamp) {
    const date = new Date(unixTimestamp);
    return `${date.getMonth() + 1}/${date.getDate()}/${date.getFullYear()}`;
}

export function formatDate(unixTimestamp) {
    let d = new Date(unixTimestamp - 2 * 3600 * 1000), pad = n => ('0' + n).slice(-2);
    return `${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${d.getFullYear().toString().slice(-2)} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export async function getUserId() {
    return parseInt(new URLSearchParams(window.location.search).get('userId')) || -1;
}

export function onFileChange(event) {
    this.selectedFile = event.target.files[0];
}

export function isCommentValid(comment) {
    return comment && comment.length > 0 && comment.split(' ').join('').length > 0;
}

export function openPost(id){
    window.location.href = `/html/viewposts.html?postId=${id}`;
}

export async function getUsernameById(userId) {
    const user = await fetchUserDetails(userId);
    return user ? (user.Nickname || `${user.FirstName} ${user.LastName}`) : 'Unknown User';
}

export async function getGroupNameById(groupId) {
    const group = await fetchGroupDetails(groupId);
    return group ? group.Title : 'Unknown Group';
}

import { fetchGroupDetails, fetchUserDetails } from "./api.js";