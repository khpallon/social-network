import { WebSocketAPI, fetchGroupMessages, fetchPrivateMessages } from "./api.js";

export const chatComponent = {
    data() {
        return {
            messages: [],
            ReceiverId: null,
            isGroupChat: false,
            messageToSend: '',
        };
    },
    async mounted() {
        this.ReceiverId = this.propReceiverId;
        this.isGroupChat = this.propIsGroupChat;

        await this.initWebSocket();
        await this.updateChat(this.ReceiverId);
        window.addEventListener('chat-opened', this.handleChatOpened);
        window.addEventListener('loading-complete', this.handleLoadingComplete);
    },
    beforeUnmount() {
        window.removeEventListener('chat-opened', this.handleChatOpened);
    },
    props: {
        propReceiverId: Number,
        propIsGroupChat: Boolean,
        getNicknameById: Function,
    },
    methods: {
        sendMessage() {
            const messageData = {
                ToGroup: this.isGroupChat, 
                ReceiverId: this.ReceiverId, 
                Message: this.messageToSend
            };
            if (this.messageToSend.trim()) {
                window.wsAPI.sendMessage(messageData);
                this.messageToSend = '';
            }
        },
        async updateChat(receiverId) {
            this.ReceiverId = receiverId;
            this.messages = [];
            this.isGroupChat = this.propIsGroupChat;
            
            if (this.isGroupChat) {
                await this.loadGroupMessages(receiverId);
            } else {
                await this.loadPrivateMessages(receiverId);
            }
            this.scrollToBottom();
        },
        async initWebSocket() {
            const messageFilter = (message) => {
                if (this.isGroupChat) {
                    return message.GroupId === this.ReceiverId;
                } else {
                    return !message.GroupId && (message.ReceiverId === this.ReceiverId || message.SenderId === this.ReceiverId);
                }
            };
            
            window.wsAPI = await WebSocketAPI.getInstance(messageFilter);
            window.wsAPI.setOnMessageCallback((message) => {
                this.messages.push(message);
            });
        },
        async loadPrivateMessages(userId) {
            this.messages = await fetchPrivateMessages(userId);
        },
        async loadGroupMessages(groupId) {
            this.messages = await fetchGroupMessages(groupId);
        },
        handleEnterPress() {
            this.sendMessage();
        },
        handleChatOpened(event) {
            const { receiverId } = event.detail;
            this.updateChat(receiverId);
        },
        scrollToBottom() {
            setTimeout(() => {
                const container = this.$refs.messagesContainer;
                if (container) {
                    container.scrollTop = container.scrollHeight;
                }
            }, 0);
        },
        handleLoadingComplete() {
            this.scrollToBottom();
        },
    },
    template: `
    <div class="chat-container">
        <div class="messages" ref="messagesContainer">
            <div v-for="message in messages" :key="message.id" class="message">
                <strong>{{ getNicknameById(message.SenderId) }}</strong>: {{ message.Message }}
            </div>
        </div>
        <input type="text" v-model="messageToSend" placeholder="Type a message..." @keyup.enter="handleEnterPress">
        <button @click="sendMessage" :disabled="!messageToSend.trim()">Send</button>
    </div>
`,
};
