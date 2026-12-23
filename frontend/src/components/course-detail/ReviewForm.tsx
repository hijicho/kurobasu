import { useState, type ReactNode } from 'react';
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
import { getApiErrorMessage } from '@/lib/api';

export type ReviewCategory = 'pros' | 'cons' | 'others' | 'criteria' | 'test_bring_in';

interface ReviewFormProps {
  onSubmit: (review: { type: ReviewCategory; comment: string }) => Promise<void> | void;
  // おすすめ度（星）の入力欄。口コミとセットで投稿する
  ratingSection: ReactNode;
  hasScore: boolean;
  disabled?: boolean;
  disabledMessage?: string;
}

const categoryOptions: { value: ReviewCategory; label: string }[] = [
  { value: 'pros', label: '良かったところ' },
  { value: 'cons', label: '悪かったところ' },
  { value: 'criteria', label: '評価基準' },
  { value: 'test_bring_in', label: 'テスト持ち込み' },
  { value: 'others', label: 'その他の情報' },
];

const CRITERIA_CHOICES = ['出席点あり', '期末テスト', '中間テスト', '期末レポート', '中間レポート', '毎回の課題'];
const TEST_BRING_IN_CHOICES = ['持ち込みなし', 'レジュメ', '自筆ノート', '教科書'];

const choicesByCategory: Partial<Record<ReviewCategory, string[]>> = {
  criteria: CRITERIA_CHOICES,
  test_bring_in: TEST_BRING_IN_CHOICES,
};

export function ReviewForm({
  onSubmit,
  ratingSection,
  hasScore,
  disabled = false,
  disabledMessage,
}: ReviewFormProps) {
  const [type, setType] = useState<ReviewCategory>('pros');
  const [comment, setComment] = useState('');
  const [selectedChoices, setSelectedChoices] = useState<string[]>([]);
  const [submitted, setSubmitted] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const choices = choicesByCategory[type];
  const value = choices ? selectedChoices.join('、') : comment;
  // おすすめ度と口コミの両方がそろったときだけ投稿できる
  const canSubmit = !disabled && !submitting && hasScore && value.trim() !== '';

  const handleCategoryChange = (next: ReviewCategory) => {
    setType(next);
    setComment('');
    setSelectedChoices([]);
  };

  const toggleChoice = (choice: string) => {
    setSelectedChoices((prev) =>
      prev.includes(choice) ? prev.filter((c) => c !== choice) : [...prev, choice]
    );
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (canSubmit) setConfirmOpen(true);
  };

  const handleConfirm = async () => {
    if (!canSubmit) return;

    setSubmitting(true);
    setError(null);
    try {
      await onSubmit({ type, comment: value.trim() });
      setComment('');
      setSelectedChoices([]);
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

      <form onSubmit={handleSubmit} className="space-y-4">
        {ratingSection}

        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
          {categoryOptions.map((option) => (
            <button
              key={option.value}
              type="button"
              onClick={() => handleCategoryChange(option.value)}
              disabled={disabled || submitting}
              className={`rounded-xl border px-3 py-2 text-sm transition-colors ${
                type === option.value
                  ? 'border-[#2B4DCA] bg-blue-50 text-[#2B4DCA]'
                  : 'border-gray-200 bg-white text-gray-600 hover:border-blue-200 hover:bg-blue-50'
              } disabled:cursor-not-allowed disabled:opacity-50`}
            >
              {option.label}
            </button>
          ))}
        </div>

        {choices ? (
          <div className="flex flex-wrap gap-2">
            {choices.map((choice) => {
              const isSelected = selectedChoices.includes(choice);
              return (
                <button
                  key={choice}
                  type="button"
                  onClick={() => toggleChoice(choice)}
                  disabled={disabled || submitting}
                  aria-pressed={isSelected}
                  className={`rounded-full border px-3 py-1.5 text-sm transition-colors ${
                    isSelected
                      ? 'border-[#2B4DCA] bg-[#2B4DCA] text-white'
                      : 'border-gray-200 bg-white text-gray-600 hover:border-blue-200 hover:bg-blue-50'
                  } disabled:cursor-not-allowed disabled:opacity-50`}
                >
                  {choice}
                </button>
              );
            })}
          </div>
        ) : (
          <textarea
            value={comment}
            onChange={(e) => setComment(e.target.value)}
            placeholder={`${categoryOptions.find((option) => option.value === type)?.label}を入力`}
            rows={4}
            disabled={disabled || submitting}
            className="w-full px-3 py-2 border border-gray-200 rounded-xl text-sm resize-none focus:outline-none focus:border-blue-400 focus:ring-1 focus:ring-blue-200 transition-colors disabled:bg-gray-50 disabled:text-gray-400"
          />
        )}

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
