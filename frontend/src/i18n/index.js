import { createI18n } from 'vue-i18n'
import en from './locales/en.js'
import ru from './locales/ru.js'
import uz from './locales/uz.js'

const i18n = createI18n({
    legacy: false,
    locale: localStorage.getItem('simplessh-language') || 'en',
    fallbackLocale: 'en',
    messages: { en, ru, uz },
})

export default i18n
