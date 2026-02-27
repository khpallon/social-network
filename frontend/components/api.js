import { showErrorNotification, showNotification } from "./notifications.js";
import { getUsernameById, getGroupNameById } from "./utils.js";

export const axiosHeadersJson = { headers: { 'Content-Type': 'application/json' } };
export const axiosHeadersPlainText = { headers: { 'Content-Type': 'text/plain' } };
export const axiosHeadersFormData = { headers: { 'Content-Type': 'multipart/form-data' } }

export async function handleApiRequest(requestFn) {
    try {
        const response = await requestFn();
        return response;
    } catch (error) {
        console.error("API request error:", error);
        showErrorNotification('An error occurred. Please try again.');
        return null;
    }
}

export async function handleApiRequestWithNotification(apiCallFunction, successMessage, errorMessage) {
    const response = await handleApiRequest(apiCallFunction);
    if (response) {
        const message = typeof successMessage === 'function' ? successMessage(response) : successMessage;
        showNotification(message);
        return response;
    } else {
        showErrorNotification(errorMessage);
        return null;
    }
}

export const checkLoginState = async () => {
    try {
        const { data } = await axios.get('/api/currentuser');
        return parseInt(data) > 0 ? parseInt(data) : null;
    } catch (error) {
        console.error("checking login state error:", error);
        showErrorNotification('An error occurred. Please try again.');
        return null;
    }
};

export async function fetchUserDetails(userId) {
    const response = await handleApiRequest(() => axios.post('/api/getuserdata', userId.toString(), axiosHeadersPlainText));
    return response.data
}

export async function fetchGroupDetails(groupId) {
    const response = await handleApiRequest(() => axios.post('/api/getgroup', groupId.toString(), axiosHeadersPlainText));
    return response.data
}

export async function fetchPrivateMessages(userId) {
    return handleApiRequest(async () => {
        const response = await axios.post('/api/getprivatemessages', userId.toString(), axiosHeadersJson);
        return response.data;
    });
}

export async function fetchGroupMessages(groupId) {
    return handleApiRequest(async () => {
        const response = await axios.post('/api/getgroupmessages', groupId.toString(), axiosHeadersJson);
        return response.data;
    });
}

export async function fetchFollowStatus(profileUserId) {
    const response = await handleApiRequest(() => axios.post('/api/followstatus', profileUserId.toString(), axiosHeadersPlainText));
    if (response) return response.data
}

class CommentGet {
    static async fetchComments(postId) {
        try {
            const { data } = await axios.post('/api/getcomments', postId.toString());
            return data || [];
        } catch (error) {
            console.error('fetching comments error:', error);
            showErrorNotification('An error occured. Please try again.')
            return [];
        }
    }
}

class CommentPost {
    static async createComment(formData) {
        try {
            const response = await axios.post('/api/createcomment', formData, axiosHeadersFormData);
            return response.data;
        } catch (error) {
            console.error('creating comment error:', error);
            showErrorNotification('An error occured. Please try again.')
        }
    }
}

class EventPost {
    static async createEvent(groupId, eventData) {
        try {
            const payload = {
                ...eventData,
            };
            await axios.post('/api/createevent', payload);
        } catch (error) {
            console.error('err:', error);
        }
    }
}

class WebSocketAPI {
    static instance = null 
    currentUserId = null

    static async getInstance(messageFilter) {
        if (!this.instance) {
            this.instance = new WebSocketAPI();
            await this.instance.init();
        }
        this.instance.messageFilter = messageFilter;
        return this.instance;
    }


    async init() {
        const userId = await checkLoginState();
        if (userId) {
            this.currentUserId = userId
            this.connect();
        }
    }

    connect() {
        if ("WebSocket" in window) {
            this.conn = new WebSocket("ws://localhost:8000/api/chat")
            this.conn.onopen = function() {
                console.log("Connected to WS")
            }

            this.conn.onerror = function(error) {
                console.error("WS error:", error)
                showErrorNotification("Failed to connect to the chat instance")
            }

            this.conn.onmessage = (evt) => {
                const message = JSON.parse(evt.data);
                if (typeof this.messageFilter === 'function' && this.messageFilter(message)) {
                    if (typeof this.onMessageCallback === 'function') {
                        this.onMessageCallback(message);
                    }
                }
                if (this.currentUserId && message.SenderId === this.currentUserId) {
                    return; 
                }
                document.dispatchEvent(new CustomEvent('new-chat-notification', { detail: message }));
                
            };
        }
    }

    setOnMessageCallback(callback) {
        this.onMessageCallback = callback;
    }
    
    sendMessage(messageData) {
        if (this.conn && this.conn.readyState === WebSocket.OPEN) {
            this.conn.send(JSON.stringify(messageData))
        } else {
            showErrorNotification("Unable to send message. Try refreshing page.");
        }
    }

    disconnect() {
        if (this.conn) {
            this.conn.close()
            console.log("Disconnected from WS.")
        }
    }
}

async function handleChatNotification(event) {
    const notificationData = event.detail;

    const senderName = await getUsernameById(notificationData.SenderId);
    let message;
    if (notificationData.GroupId) {
        const groupName = await getGroupNameById(notificationData.GroupId);
        message = `<span class="notification-sender">${senderName}</span> in <span class="notification-group">${groupName}</span>: <span class="notification-content">${notificationData.Message}</span>`;
    } else {
        message = `<span class="notification-sender">${senderName}</span>: <span class="notification-content">${notificationData.Message}</span>`;
    }
    showNotification(message);
}

document.addEventListener('new-chat-notification', async (event) => await handleChatNotification(event));


WebSocketAPI.instance = new WebSocketAPI(null);
WebSocketAPI.instance.init(); 

export { CommentGet, CommentPost, EventPost, WebSocketAPI };
