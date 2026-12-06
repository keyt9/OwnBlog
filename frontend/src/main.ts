import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import './styles/main.css'

// AntDV 改为按需引入（unplugin-vue-components + AntDesignVueResolver，见 vite.config.ts），
// 这里不再 app.use(Antd) 全量注册；模板里的 <a-*> 由构建期自动解析。
// message / Modal 这类命令式 API 在用到的地方从 'ant-design-vue' 显式引入。

// 把构建环境写进 <html data-app-env>，方便产物核对与线上排障。
document.documentElement.dataset.appEnv = import.meta.env.VITE_APP_ENV

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.mount('#app')
