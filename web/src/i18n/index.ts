import { ref } from 'vue'
import { en } from './en'

export type Locale = 'zh-CN' | 'en-US'

export const SUPPORTED_LOCALES: Locale[] = ['zh-CN', 'en-US']
export const locale = ref<Locale>('zh-CN')

const missing = new Set<string>()

function interpolate(template: string, params?: Record<string, string | number>): string {
  if (!params) return template
  return template.replace(/\{(\w+)\}/g, (match, key: string) => {
    const value = params[key]
    return value === undefined ? match : String(value)
  })
}

/**
 * Translate a message using the Chinese source text as the key. This keeps the
 * Chinese UI readable in source and avoids shipping a second Chinese catalog.
 */
export function t(source: string, params?: Record<string, string | number>): string {
  let template = source
  if (locale.value === 'en-US') {
    const translated = en[source]
    if (translated === undefined) {
      if (import.meta.env.DEV && source && !missing.has(source)) {
        missing.add(source)
        console.warn(`[i18n] missing English message: ${source}`)
      }
    } else {
      template = translated
    }
  }
  return interpolate(template, params)
}

export function setLocale(value: Locale) {
  locale.value = value
  document.documentElement.lang = value
}

export function missingEnglishMessages(): string[] {
  return [...missing]
}

// Error codes are deliberately separate from Chinese prose so API validation
// errors can be rendered in either language without parsing message text.
const englishErrors: Record<string, string> = {
  invalid: 'The request is invalid. Please check the input and try again.',
  'invalid.name': 'Please check the name.',
  'invalid.nodes': 'Please check the application nodes.',
  'invalid.strategy': 'The load balancing strategy is invalid.',
  'invalid.health_check_type': 'The health check type is invalid.',
  'invalid.health_check_path': 'The health check path must start with /.',
  'invalid.health_check_interval': 'The health check interval is invalid.',
  'invalid.health_check_timeout': 'The health check timeout is invalid.',
  'invalid.healthy_threshold': 'The health check thresholds are invalid.',
  'invalid.passive_failure_limit': 'The passive failure limit is invalid.',
  'invalid.passive_cooldown': 'The passive cooldown is invalid.',
  'invalid.weight': 'The node weight is invalid.',
  'invalid.priority': 'The node priority is invalid.',
  'invalid.address': 'The node address is invalid.',
  'invalid.protocol': 'The site protocol is invalid.',
  'invalid.listen_port': 'The listen port is invalid.',
  'invalid.redirect_https': 'The HTTPS redirect setting is invalid.',
  'invalid.domains': 'Please check the site domains.',
  'invalid.application_code': 'The selected application service does not exist or is unavailable.',
  'invalid.application_id': 'The selected application service does not exist or is unavailable.',
  'invalid.certificate_code': 'The selected certificate does not exist or is unavailable.',
  'invalid.certificate_id': 'The selected certificate does not exist or is unavailable.',
  'invalid.proxy_timeout': 'The request timeout is invalid.',
  'invalid.max_body_size': 'The maximum request body size is invalid.',
  'invalid.options': 'Please check the advanced site options.',
  'invalid.options.ipList': 'The IP access control list is invalid.',
  'invalid.options.ipMode': 'The IP access mode is invalid.',
  'invalid.options.bufferSize': 'The buffer size is invalid.',
  'invalid.options.stripPrefix': 'The strip prefix is invalid.',
  'invalid.options.addPrefix': 'The add prefix is invalid.',
  'invalid.options.connectionLimit': 'The connection limit is invalid.',
  'invalid.options.rateLimitPerSecond': 'The rate limit is invalid.',
  'invalid.options.rateLimitBurst': 'The rate limit burst is invalid.',
  'not_found': 'The requested resource was not found.',
  'conflict': 'The operation conflicts with the current configuration.',
  'application_in_use': 'This application service is still used by enabled sites. Disable or update those sites first.',
  'site_conflict': 'The site conflicts with another site on its port or domains.',
  'site_application_missing': 'The associated application service no longer exists. Select another one.',
  'site_application_disabled': 'The associated application service is disabled. Enable it first.',
  'site_application_no_nodes': 'The associated application service has no enabled backend nodes.',
  'site_certificate_missing': 'The associated HTTPS certificate no longer exists. Select another certificate.',
  'site_certificate_invalid': 'The associated certificate is not valid yet or has an invalid status.',
  'site_certificate_expired': 'The associated certificate has expired. Renew it or select another certificate.',
  'site_certificate_domain_mismatch': 'The associated certificate does not cover all site domains.',
  'auth_blocked': 'Too many failed attempts. Please try again later.',
  'auth_invalid_credentials': 'Invalid username or password.',
  'auth_totp_unavailable': 'Two-factor authentication is not configured correctly. Contact an administrator.',
  'auth_totp_required': 'Enter the one-time verification code.',
  'auth_totp_invalid': 'The one-time verification code is incorrect.',
  'auth_totp_replay': 'This code has already been used. Wait for the next code.',
  'unauthorized': 'Please sign in again.',
  'forbidden': 'You do not have permission to perform this action.',
  'too_many': 'Too many attempts. Please try again later.',
  'internal': 'The operation failed. Please try again later.',
  'unavailable': 'The service is temporarily unavailable. Please try again later.',
}

export function localizeApiError(errorCode: string | undefined, fallback: string): string {
  if (locale.value !== 'en-US') return fallback
  if (errorCode) {
    const mapped = englishErrors[errorCode]
    if (mapped) return mapped
  }
  return 'The operation failed. Please check the input and try again.'
}
