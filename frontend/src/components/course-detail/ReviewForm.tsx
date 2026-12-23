import { useEffect, useState, type ReactNode } from 'react';
import { Send } from 'lucide-react';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { getApiErrorMessage, type OfferingTagsResponse, type ReviewInput, type ReviewType } from '@/lib/api';

export type ReviewCategory = ReviewType;

export interface ReviewSubmission {
  reviews: ReviewInput[];
  // タグ一覧を取得できていないときは undefined（自分のタグを変更しない）
  tagKeys?: string[];
}

interface ReviewFormProps {
  onSubmit: (submission: ReviewSubmission) => Promise<void> | void;
  // おすすめ度（星）の入力欄。口コミとセットで投稿する
  ratingSection: ReactNode;
  hasScore: boolean;
  tagsData: OfferingTagsResponse | null;
  disabled?: boolean;
  disabledMessage?: string;
}

type ChoiceCategory = 'criteria' | 'test_bring_in';
type TextCategory = 'pros' | 'cons' | 'others';

const choiceFields: { type: ChoiceCategory; label: string; choices: string[] }[] = [
  {
    type: 'criteria',
    label: '評価基準',
    choices: ['出席点あり', '期末テスト', '中間テスト', '期末レポート', '中間レポート', '毎回の課題'],
  },
  {
    type: 'test_bring_in',
    label: 'テスト持ち込み',
    choices: ['持ち込みなし', 'レジュメ', '自筆ノート', '教科書'],
  },
];

const textFields: { type: TextCategory; label: string }[] = [
  { type: 'pros', label: '良かったところ' },
  { type: 'cons', label: '悪かったところ' },
  { type: 'others', label: 'その他の情報' },
];

const emptyChoices: Record<ChoiceCategory, string[]> = { criteria: [], test_bring_in: [] };
const emptyTexts: Record<TextCategory, string> = { pros: '', cons: '', others: '' };

interface ChoiceGroupProps {
  label: string;
  options: { value: string; label: string }[];
  selected: string[];
  onChange: (values: string[]) => void;
  disabled: boolean;
}

// 複数選べる選択式の入力欄
function ChoiceGroup({ label, options, selected, onChange, disabled }: ChoiceGroupProps) {
  return (
    <div>
      <p className="mb-2 text-sm font-medium text-gray-700">{label}</p>
      <ToggleGroup
        type="multiple"
        aria-label={label}
        value={selected}
        onValueChange={onChange}
        disabled={disabled}
        className="flex w-full flex-wrap gap-2"
      >
        {options.map((option) => (
          <ToggleGroupItem
            key={option.value}
            value={option.value}
            className="h-auto min-w-0 flex-none rounded-full first:rounded-full last:rounded-full border border-gray-200 bg-white px-3 py-1.5 text-sm font-normal text-gray-600 transition-colors hover:border-blue-200 hover:bg-blue-50 hover:text-gray-600 data-[state=on]:border-[#2B4DCA] data-[state=on]:bg-[#2B4DCA] data-[state=on]:text-white disabled:cursor-not-allowed disabled:opacity-50"
          >
            {option.label}
          </ToggleGroupItem>
        ))}
      </ToggleGroup>
    </div>
  );
}

export function ReviewForm({
  onSubmit,
  ratingSection,
  hasScore,
  tagsData,
  disabled = false,
  disabledMessage,
}: ReviewFormProps) {
  const [choices, setChoices] = useState(emptyChoices);
  const [texts, setTexts] = useState(emptyTexts);
  const [tagKeys, setTagKeys] = useState<string[]>([]);
  const [submitted, setSubmitted] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 前に付けた自分のタグを選択済みにしておく
  useEffect(() => {
    setTagKeys(tagsData?.your_tags ?? []);
  }, [tagsData]);

  const reviews: ReviewInput[] = [
    ...choiceFields.map(({ type }) => ({ type, comment: choices[type].join('、') })),
    ...textFields.map(({ type }) => ({ type, comment: texts[type].trim() })),
  ].filter((review) => review.comment !== '');

  // おすすめ度と口コミ（どれか1項目以上）がそろったときだけ投稿できる。タグは任意
  const inputDisabled = disabled || submitting;
  const canSubmit = !inputDisabled && hasScore && reviews.length > 0;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (canSubmit) setConfirmOpen(true);
  };

  const handleConfirm = async () => {
    if (!canSubmit) return;

    setSubmitting(true);
    setError(null);
    try {
      await onSubmit({ reviews, tagKeys: tagsData ? tagKeys : undefined });
      setChoices(emptyChoices);
      setTexts(emptyTexts);
      setSubmitted(true);
      setTimeout(() => setSubmitted(false), 3000);
    } catch (err) {
      setError(getApiErrorMessage(err, '投稿に失敗しました。入力内容と通信状況を確認してください。'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="bg-white border border-gray-200 rounded-2xl p-4 md:p-6">
      <h3 className="text-base md:text-lg mb-4">おすすめ度と口コミを投稿する</h3>

      {submitted && (
        <div className="mb-4 px-4 py-3 bg-blue-50 border border-blue-200 rounded-xl text-blue-700 text-sm">
          投稿しました。口コミは管理者の承認後に掲載されます。
        </div>
      )}

      {error && (
        <div className="mb-4 px-4 py-3 bg-red-50 border border-red-200 rounded-xl text-red-700 text-sm">
          {error}
        </div>
      )}

      {disabled && disabledMessage && (
        <div className="mb-4 px-4 py-3 bg-gray-50 border border-gray-200 rounded-xl text-gray-600 text-sm">
          {disabledMessage}
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-6">
        {ratingSection}

        <div className="space-y-4 border-t border-gray-100 pt-6">
          <div>
            <p className="text-sm font-medium text-gray-700">口コミ（どれか1つ以上必須）</p>
            <p className="mt-1 text-xs md:text-sm text-gray-600">
              評価基準・テスト持ち込み・自由記述のうち、書けるものだけで大丈夫です。
            </p>
          </div>

          {choiceFields.map((field) => (
            <ChoiceGroup
              key={field.type}
              label={field.label}
              options={field.choices.map((choice) => ({ value: choice, label: choice }))}
              selected={choices[field.type]}
              onChange={(values) => setChoices((prev) => ({ ...prev, [field.type]: values }))}
              disabled={inputDisabled}
            />
          ))}

          {tagsData && (
            <ChoiceGroup
              label="タグ（任意）"
              options={tagsData.tags.map((tag) => ({ value: tag.key, label: tag.label }))}
              selected={tagKeys}
              onChange={setTagKeys}
              disabled={inputDisabled}
            />
          )}
        </div>

        <div className="space-y-4 border-t border-gray-100 pt-6">
          <p className="text-sm font-medium text-gray-700">自由記述</p>
          {textFields.map((field, index) => (
            <div key={field.type}>
              <label htmlFor={`review-${field.type}`} className="mb-2 block text-sm font-medium text-gray-700">
                {index + 1}. {field.label}
              </label>
              <textarea
                id={`review-${field.type}`}
                value={texts[field.type]}
                onChange={(e) => {
                  const { value } = e.target;
                  setTexts((prev) => ({ ...prev, [field.type]: value }));
                }}
                placeholder={`${field.label}を入力`}
                rows={3}
                disabled={inputDisabled}
                className="w-full px-3 py-2 border border-gray-200 rounded-xl text-sm resize-none focus:outline-none focus:border-blue-400 focus:ring-1 focus:ring-blue-200 transition-colors disabled:bg-gray-50 disabled:text-gray-400"
              />
            </div>
          ))}
        </div>

        <div className="flex flex-wrap items-center justify-end gap-3">
          <p className="text-xs md:text-sm text-gray-600">おすすめ度と口コミの両方を入力すると投稿できます。</p>
          <button
            type="submit"
            disabled={!canSubmit}
            className="flex items-center gap-2 px-4 py-2 md:px-6 md:py-3 bg-[#2B4DCA] text-white rounded-xl text-sm md:text-base hover:bg-blue-700 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
          >
            <Send className="w-4 h-4" />
            {submitting ? '投稿中' : '投稿する'}
          </button>
        </div>
      </form>

      <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <AlertDialogContent className="bg-white">
          <AlertDialogHeader>
            <AlertDialogTitle className="text-black">おすすめ度と口コミを投稿しますか？</AlertDialogTitle>
            <AlertDialogDescription className="text-gray-600">
              皆様の評価の上で成り立っています。くれぐれも正当な評価をお願いいたします。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel className="border-gray-200 bg-white text-black hover:bg-gray-50">
              キャンセル
            </AlertDialogCancel>
            <AlertDialogAction
              onClick={handleConfirm}
              className="bg-[#2B4DCA] text-white hover:bg-[#243fa8] disabled:cursor-not-allowed disabled:opacity-50"
            >
              投稿する
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
