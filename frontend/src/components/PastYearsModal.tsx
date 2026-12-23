'use client'

import { X } from 'lucide-react'

interface PastYearsModalProps {
  isOpen: boolean
  onClose: () => void
}

const sheetUrl = (id: string) => `https://docs.google.com/spreadsheets/d/${id}/edit`

// 1学期につき1リンク
const singlePastTerms = [
  { label: '2026年度 前期', href: 'https://kurobasu.vercel.app/' },
  { label: '2025年度 後期', href: sheetUrl('1YR5jyjUK6-2zwryLv-ZzIQD7in8gm1QtFhLcg-rww8A') },
  { label: '2025年度 前期', href: sheetUrl('1tBPRKw3MnphDgonM8SDXygN1MK3FfAvPd-hZPFPV45k') },
  { label: '2024年度 後期', href: sheetUrl('1oq5iIIuyrVzrgfWL-JPMMRYJ8BDb8Kc6Gv-EuU5OTC4') },
  { label: '2024年度 前期', href: sheetUrl('1OOzL0INIcuC1HxTAYQkAUsSnyh2F1NfjC39PhU24BEM') },
  { label: '2023年度 後期', href: sheetUrl('1YCGtAmefqgCj1YyL9GtR58iMIo6kX9nyv3G2U0l3h60') },
  { label: '2023年度 前期', href: sheetUrl('15egQTSz9QQAlu_VK5UW6DX9fR9LeKI6labiTiTVv7Uw') },
]

// スプレッドシート版（分野ごとに分かれている学期。2020年度後期は存在しない）
const dividedSheetPastTerms = [
  {
    label: '2022年度 後期',
    general: '1fcYfNyVLvPYgHyoLxXb_wk8MD1Lw3xv7WrsQf_RlTnY',
    humanities: '1HYM0_uarWCN6B_2zRg6frX4QH0-yk2e-EcOFjQqZesc',
    science: '1mlzEijYGSjAH5k9axSXZGpwPhT4wyOVCQ7cPfqvOJWA',
    english: '1POE17-Il3JU1a4AqtF1RTow7yLMAXSx8zWFpixPKeFU',
  },
  {
    label: '2022年度 前期',
    general: '1F4Tz-kT3sbeS7qT1Hmb0lC91IG-DwbLtawViQ41pDVA',
    humanities: '1GUsh5a4SKn7_od8Cz9r2KFFCaR4ihPVv3X7vB4-Hj5w',
    science: '18jqYMNVLicx8CPqkH2miBu8_vgortjPHpi8q8rKQ_2I',
    english: '1Hwtp3Z7Qav5CHruWR_iKn1Ga7AFxkfNfxjesqpQC4Rc',
  },
  {
    label: '2021年度 後期',
    general: '1OYfJlo8FuLpp6L6z3OmYBIeroX4bpjQA5ONP7o-od80',
    humanities: '1Qns4BpOk_C3tmpvfPZ3rRqbsxehgpcVl',
    science: '1gj78E8pVQEPZXY9SX4iC4ekU9hS8-ZuE78K27Al9M7c',
    english: '1M7HUn0JeVgk6WxvrNX6i7WH33K3WDwK8',
  },
  {
    label: '2021年度 前期',
    general: '1q6kv9qHHl8fE06kKqqCQ9bL3bdpwgT64KPydEm-PukU',
    humanities: '1_7sXsNLVFZaneAPDT9wnRP8GNV3rADNgpSov4gfzbvg',
    science: '1NqJ_Sdm4_hpNKGT945smv_0CpR3-Pr9XaRCt-sFmLjw',
    english: '1qJGkvBZzXv-MzomZL-Drhey6g5_0eNu8E0V-8hR2UbQ',
  },
  {
    label: '2020年度 前期',
    general: '1tEz-VbiP7lVQfAcCtYaMVsYTcFyinZTAVMTwkD0nB0Q',
    humanities: '1_7sXsNLVFZaneAPDT9wnRP8GNV3rADNgpSov4gfzbvg',
    science: '1NqJ_Sdm4_hpNKGT945smv_0CpR3-Pr9XaRCt-sFmLjw',
    english: '1qJGkvBZzXv-MzomZL-Drhey6g5_0eNu8E0V-8hR2UbQ',
  },
  {
    label: '2019年度 後期',
    general: '131eC0OcAXyP3sTe-OckNrFcTy8C0kwrkRN8zW6nAM0c',
    humanities: '1CjTUE8GsJTRSQnJzdgs_4kWLhTTlVH8z6hQR-ruqTlU',
    science: '1B6jaWBXmDdTZxNL0H4Sb4bFsu_QAbQAgnbR4nJUAiRc',
    english: '1VKjlBLRLYsBoY0DTgwsFNj3gwO45_-AkHJHM4xS_1tw',
  },
  {
    label: '2019年度 前期',
    general: '1Xhkb59ynN2Q8CX9cSn1Ofq7QYre-pG7EO9Chdu81RZk',
    humanities: '1-FNYMNCiC7g-om-YowdFXOOU5bEQmfppsJHuVkGRcbs',
    science: '1royfmR7POGdL2IgRtMhC6btFLpxVCkh_asGxX6NHVRo',
    english: '1_d4P5jqaXzQSuLnFqnZMBGetVXXN5bH3wQRRL99rlfg',
  },
]

const linkClassName = 'text-theme-primary hover:underline font-bold'

export function PastYearsModal({ isOpen, onClose }: PastYearsModalProps) {
  if (!isOpen) return null

  return (
    <div className="fixed inset-0 z-50 flex items-end md:items-center justify-center bg-black bg-opacity-50">
      <div className="bg-white w-full md:max-w-2xl md:rounded-2xl rounded-t-2xl max-h-[80vh] overflow-y-auto">
        <div className="sticky top-0 bg-white border-b border-gray-200 p-4 flex items-center justify-between">
          <h2 className="text-lg">過去の年度</h2>
          <button
            onClick={onClose}
            aria-label="閉じる"
            className="p-2 hover:bg-gray-100 rounded-lg transition-colors"
          >
            <X className="w-5 h-5" />
          </button>
        </div>
        <div className="p-6 space-y-4">
          {singlePastTerms.map((term) => (
            <div key={term.label}>
              <a href={term.href} target="_blank" rel="noopener noreferrer" className={linkClassName}>{term.label}</a>
            </div>
          ))}
          {dividedSheetPastTerms.map((term) => (
            <div key={term.label}>
              <p className="mb-2 font-bold">{term.label}</p>
              <div className="flex flex-wrap gap-4 text-sm">
                {[
                  { name: '般教', id: term.general },
                  { name: '文系専門', id: term.humanities },
                  { name: '理系専門', id: term.science },
                  { name: '英語', id: term.english },
                ].map((sheet) => (
                  <a key={sheet.name} href={sheetUrl(sheet.id)} target="_blank" rel="noopener noreferrer" className={linkClassName}>
                    {sheet.name}
                  </a>
                ))}
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
