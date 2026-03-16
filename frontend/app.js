// 极简云笔记官网 - 前端逻辑

const { createApp } = Vue

createApp({
  data() {
    return {
      registerForm: {
        phone: '',
        code: '',
        password: ''
      },
      countdown: 0,
      API_BASE: 'http://localhost:8080/api'
    }
  },
  methods: {
    goHome() {
      window.scrollTo({ top: 0, behavior: 'smooth' })
    },
    
    scrollTo(id) {
      const el = document.getElementById(id)
      if (el) {
        el.scrollIntoView({ behavior: 'smooth' })
      }
    },
    
    goTo(path) {
      // 单页应用模式，所有内容在同一页面
      // 这里模拟页面跳转，滚动到对应区域
      if (path === '/download') {
        this.scrollTo('download')
      }
    },
    
    async sendCode() {
      if (!this.registerForm.phone) {
        alert('请输入手机号')
        return
      }
      
      if (!/^1[3-9]\d{9}$/.test(this.registerForm.phone)) {
        alert('请输入正确的手机号')
        return
      }
      
      try {
        const res = await fetch(`${this.API_BASE}/send-code`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ phone: this.registerForm.phone })
        })
        const data = await res.json()
        
        if (data.code === 0) {
          alert(`验证码已发送（演示：${data.data.code}）`)
          this.countdown = 60
          const timer = setInterval(() => {
            this.countdown--
            if (this.countdown <= 0) clearInterval(timer)
          }, 1000)
        } else {
          alert(data.message || '发送失败')
        }
      } catch (e) {
        alert('请求失败，请确保后端服务已启动')
      }
    },
    
    async handleRegister() {
      if (!this.registerForm.phone || !this.registerForm.code || !this.registerForm.password) {
        alert('请填写完整信息')
        return
      }
      
      if (this.registerForm.password.length < 6 || this.registerForm.password.length > 12) {
        alert('密码长度需为6-12位')
        return
      }
      
      try {
        const res = await fetch(`${this.API_BASE}/register`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            phone: this.registerForm.phone,
            code: this.registerForm.code,
            password: this.registerForm.password
          })
        })
        const data = await res.json()
        
        if (data.code === 0) {
          alert('注册成功！')
          this.registerForm = { phone: '', code: '', password: '' }
        } else {
          alert(data.message || '注册失败')
        }
      } catch (e) {
        alert('请求失败，请确保后端服务已启动')
      }
    }
  }
}).mount('#app')
