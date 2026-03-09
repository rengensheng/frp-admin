import axios, { type AxiosInstance, type AxiosRequestConfig, type AxiosResponse } from 'axios'
import { useMessage } from 'naive-ui'

const request: AxiosInstance = axios.create({
  baseURL: '',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
request.interceptors.request.use(
  (config) => {
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse) => {
    const { code, message } = response.data
    if (code !== 0) {
      const msg = useMessage()
      msg.error(message || '请求失败')
      return Promise.reject(new Error(message))
    }
    return response.data
  },
  (error) => {
    const msg = useMessage()
    if (error.response) {
      switch (error.response.status) {
        case 401:
          msg.error('未授权')
          break
        case 403:
          msg.error('禁止访问')
          break
        case 404:
          msg.error('接口不存在')
          break
        case 500:
          msg.error('服务器错误')
          break
        default:
          msg.error(error.response.data?.message || '请求失败')
      }
    } else if (error.request) {
      msg.error('网络错误')
    } else {
      msg.error('请求配置错误')
    }
    return Promise.reject(error)
  }
)

export default request
