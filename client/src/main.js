import { createApp } from 'vue'
import './style.css'
import App from './App.vue'
// createApp(App).mount('#app')

import router from './router/index.js'  // 引入路由
import axios from "axios"               // 引入网络

const app = createApp(App)

// 加载路由
app.use(router)
app.config.globalProperties.$axios = axios


app.mount('#app')
