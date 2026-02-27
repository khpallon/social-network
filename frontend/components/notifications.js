let globalNotifications = []; 
let notificationsQueue = [];
let isAnimating = false;

export function fetchNotifications() {
    axios.get('/api/getnotifications')
        .then(response => {
            globalNotifications = response.data;
            updateNotificationCount();
        })
        .catch(error => console.error('fetching notifications error:', error));
}

export function updateNotificationCount() {
    const count = globalNotifications.length;
    const countElement = document.getElementById('notificationCount');
    if (countElement) countElement.innerText = count;
}

export function showNotifications() {
    if (isAnimating) return;

    let notificationsContainer = document.getElementById('notificationsContainer');
    if (!notificationsContainer) {
        notificationsContainer = document.createElement('div');
        notificationsContainer.id = 'notificationsContainer';
        const headerContainer = document.getElementById('header-container');
        if (headerContainer) {
            headerContainer.appendChild(notificationsContainer);
        }
    }

    notificationsContainer.innerHTML = '';

    if (globalNotifications.length === 0) {
        notificationsContainer.innerHTML = '<p class="notification-item">No notifications</p>';
    } else {
        globalNotifications.forEach(notification => {
            const notificationElement = createNotificationsElement(notification);
            notificationsContainer.appendChild(notificationElement);
        });
    }

    isAnimating = true;
    if (notificationsContainer.classList.contains('show')) {
        notificationsContainer.classList.remove('show');
        setTimeout(() => {
            notificationsContainer.style.display = 'none';
            isAnimating = false; 
        }, 500); 
    } else {
        notificationsContainer.style.display = 'block';
        setTimeout(() => {
            notificationsContainer.classList.add('show');
            isAnimating = false; 
        }, 10);
    }
}

function createNotificationsElement(notification) {
    const notificationElement = document.createElement('div');
    notificationElement.className = 'notification-item';
    let messageContent = '';
    switch(notification.Type) {
        case 'groupEvent':
            messageContent = `🎉  Hey there! Just a heads-up, group you're in, <span class="notification-message">${notification.Message}</span>. <br> Make sure to let your peers know if you're coming!`;
            break;
        case 'groupRequest':
            messageContent = `🤝 Hi! You've received request for one of your Teams! <span class="notification-message">${notification.Message}</span>. <br> Take a moment to review their application.`;
            break;
        case 'followRequest':
            messageContent = `👤 Hello! <span class="notification-message">${notification.Message}</span>. <br> Go ahead and check out the profile.`;
            break;
        case 'groupInvite':
            messageContent = `💌 Wakie-wakie, team invite! <br> <span class="notification-message">${notification.Message}</span>. <br> Feel free to accept or decline as you like.`;
            break;
    }
    notificationElement.innerHTML = messageContent;
    return notificationElement;
}

export function showErrorNotification(message) {
    const notification = createNotificationElement(message, 'error-notification');
    animateNotification(notification);
}

export function showNotification(message) {
    const notification = createNotificationElement(message, 'notification');
    animateNotification(notification);
}

function createNotificationElement(message, className) {
    const notification = document.createElement('div');
    notification.className = className;
    notification.innerHTML = message;
    document.body.appendChild(notification);
    return notification;
}
function animateNotification(notification) {
    notificationsQueue.push(notification);
    setTimeout(() => {
        notification.classList.add('show');
        updateNotificationsPosition();
    }, 10);
    setTimeout(() => {
        notification.classList.add('hide');
        setTimeout(() => {
            notification.remove();
            notificationsQueue = notificationsQueue.filter(n => n !== notification);
            updateNotificationsPosition();
        }, 500);
    }, 7500);
}

function updateNotificationsPosition() {
    let verticalOffset = 50
    notificationsQueue.forEach((notification, index) => {
        if (index > 0) {
            const previousNotification = notificationsQueue[index - 1]
            verticalOffset += previousNotification.offsetHeight + 10
        }
        notification.style.top = `${verticalOffset}px`
    });
}