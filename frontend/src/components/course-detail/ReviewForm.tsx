import { useEffect, useState, type ReactNode } from 'react';
import { Check, Send } from 'lucide-react';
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

type TextCategory = 'pros' | 'cons' | 'others';

// 評価基準の選択肢。TEST を選んだときだけテスト持ち込みも選べる
const TEST = 'テスト';
const CRITERIA_CHOICES = [TEST, 'レポート', '毎回の課題', '出席点'];

// NO_BRING_IN はほかの選択肢と同時に選べない
const NO_BRING_IN = '持ち込みなし';
const BRING_IN_CHOICES = ['自筆ノート', '教科書', NO_BRING_IN];

// 口コミの項目を切り替えるボタン。テスト持ち込みは評価基準の中で選ぶ
type Tab = 'criteria' | TextCategory;

const textFields: { type: TextCategory; label: string }[] = [
  { type: 'pros', label: '良かったところ' },
  { type: 'cons', label: '悪かったところ' },
  { type: 'others', label: 'その他の情報' },
];

// 「持ち込みなし」を選んだらそれだけにし、ほかを選んだら「持ち込みなし」を外す
function nextBringIn(prev: string[], next: string[]) {
  if (next.length < 2 || !next.includes(NO_BRING_IN)) return next;
  return prev.includes(NO_BRING_IN) ? next.filter((choice) => choice !== NO_BRING_IN) : [NO_BRING_IN];
}

const emptyTexts: Record<TextCategory, string> = { pros: '', cons: '', others: '' };

// 口コミの項目を切り替える四角いボタン（選択中は青枠・薄い青背景）
const optionClass =
  'h-auto min-w-0 rounded-xl first:rounded-xl last:rounded-xl border border-gray-200 bg-white px-3 py-2.5 text-xs sm:text-sm font-normal text-gray-600 transition-colors hover:border-blue-200 hover:bg-blue-50 hover:text-gray-600 data-[state=on]:border-[#2B4DCA] data-[state=on]:bg-blue-50 data-[state=on]:text-[#2B4DCA] data-[state=on]:font-medium disabled:cursor-not-allowed disabled:opacity-50';

// 複数選べる選択肢の丸いボタン（タグ、評価基準、テスト持ち込み）
const pillClass =
  'h-auto min-w-0 flex-none rounded-full first:rounded-full last:rounded-full border border-gray-200 bg-white px-3 py-1.5 text-xs sm:text-sm font-normal text-gray-600 transition-colors hover:border-blue-200 hover:bg-blue-50 hover:text-gray-600 data-[state=on]:border-[#2B4DCA] data-[state=on]:bg-[#2B4DCA] data-[state=on]:text-white disabled:cursor-not-allowed disabled:opacity-50';

interface FieldRowProps {
  label: string;
  note?: '必須' | '任意';
  children: ReactNode;
}

// 1項目分の行。PCでは左に項目名・右に入力欄、スマホでは縦に並べる
function FieldRow({ label, note, children }: FieldRowProps) {
  return (
    <div className="grid gap-3 py-5 md:grid-cols-[160px_1fr] md:gap-6">
      <div className="flex items-center gap-2 self-start md:pt-2.5">
        <p className="text-sm md:text-base font-bold text-black">{label}</p>
        {note && (
          <span
            className={`rounded px-1.5 py-0.5 text-[10px] font-medium ${
              note === '必須' ? 'bg-[#2B4DCA] text-white' : 'bg-gray-100 text-gray-600'
            }`}
          >
            {note}
          </span>
        )}
      </div>
      <div className="min-w-0">{children}</div>
    </div>
  );
}

interface PillGroupProps {
  label: string;
  options: { value: string; label: string }[];
  selected: string[];
  onChange: (values: string[]) => void;
  disabled: boolean;
  className?: string;
}

function PillGroup({ label, options, selected, onChange, disabled, className = '' }: PillGroupProps) {
  return (
    <ToggleGroup
      type="multiple"
      aria-label={label}
      value={selected}
      onValueChange={onChange}
      disabled={disabled}
      className={`flex w-full flex-wrap gap-2 ${className}`}
    >
      {options.map((option) => (
        <ToggleGroupItem key={option.value} value={option.value} className={pillClass}>
          {option.label}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}

const toOptions = (choices: string[]) => choices.map((choice) => ({ value: choice, label: choice }));

export function ReviewForm({
  onSubmit,
  ratingSection,
  hasScore,
  tagsData,
  disabled = false,
  disabledMessage,
}: ReviewFormProps) {
  const [criteria, setCriteria] = useState<string[]>([]);
  const [bringIn, setBringIn] = useState<string[]>([]);
  const [texts, setTexts] = useState(emptyTexts);
  // 入力欄を表示中の項目。切り替えても、ほかの項目に書いた内容は残る
  const [activeType, setActiveType] = useState<Tab>('criteria');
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
    { type: 'criteria' as const, comment: criteria.join('、') },
    { type: 'test_bring_in' as const, comment: bringIn.join('、') },
    ...textFields.map(({ type }) => ({ type, comment: texts[type].trim() })),
  ].filter((review) => review.comment !== '');

  const activeText = textFields.find((field) => field.type === activeType);

  // おすすめ度と口コミ（どれか1項目以上）がそろったときだけ投稿できる。タグは任意
  const inputDisabled = disabled || submitting;
  const canSubmit = !inputDisabled && hasScore && reviews.length > 0;

  const handleCriteriaChange = (values: string[]) => {
    setCriteria(values);
    // 「テスト」を外したら、見えなくなる持ち込みの選択も消す
    if (!values.includes(TEST)) setBringIn([]);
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
      await onSubmit({ reviews, tagKeys: tagsData ? tagKeys : undefined });
      setCriteria([]);
      setBringIn([]);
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
      <p className="text-xs font-semibold text-[#2B4DCA]">去年この授業を受けた人へ</p>
      <h3 className="mb-4 text-base md:text-lg">おすすめ度と口コミを投稿する</h3>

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

      <form onSubmit={handleSubmit}>
        <div className="divide-y divide-gray-100 border-y border-gray-100">
          <FieldRow label="おすすめ度" note="必須">
            {ratingSection}
          </FieldRow>

          {tagsData && (
            <FieldRow label="タグ" note="任意">
              <PillGroup
                label="タグ"
                options={tagsData.tags.map((tag) => ({ value: tag.key, label: tag.label }))}
                selected={tagKeys}
                onChange={setTagKeys}
                disabled={inputDisabled}
                className="md:min-h-10 md:items-center"
              />
            </FieldRow>
          )}

          <FieldRow label="口コミ" note="必須">
            {/* PCでは横1列に4つ、スマホでは2つずつ並べる */}
            <ToggleGroup
              type="single"
              aria-label="口コミの項目"
              value={activeType}
              onValueChange={(next) => {
                // 選択中のボタンをもう一度押しても未選択にはしない
                if (next) setActiveType(next as Tab);
              }}
              disabled={inputDisabled}
              className="grid w-full grid-cols-2 gap-2 sm:grid-cols-4"
            >
              {[{ type: 'criteria', label: '評価基準' }, ...textFields].map((field) => (
                <ToggleGroupItem
                  key={field.type}
                  value={field.type}
                  className={`${optionClass} relative px-1`}
                >
                  {field.label}
                  {reviews.some((review) => review.type === field.type) && (
                    <Check
                      className="absolute -right-1 -top-1 h-4 w-4 rounded-full bg-[#2B4DCA] p-0.5 text-white"
                      aria-label="入力済み"
                    />
                  )}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>

            {activeType === 'criteria' && (
              <div className="mt-2 rounded-xl border border-gray-200 p-3">
                <p className="mb-2 text-xs text-gray-600">当てはまるものを選んでください（複数選べます）</p>
                <PillGroup
                  label="評価基準"
                  options={toOptions(CRITERIA_CHOICES)}
                  selected={criteria}
                  onChange={handleCriteriaChange}
                  disabled={inputDisabled}
                />
                {criteria.includes(TEST) && (
                  <div className="mt-3 border-t border-gray-100 pt-3">
                    <p className="mb-2 text-xs text-gray-600">テストに持ち込めるもの（任意）</p>
                    <PillGroup
                      label="テスト持ち込み"
                      options={toOptions(BRING_IN_CHOICES)}
                      selected={bringIn}
                      onChange={(values) => setBringIn((prev) => nextBringIn(prev, values))}
                      disabled={inputDisabled}
                    />
                  </div>
                )}
              </div>
            )}

            {activeText && (
              <textarea
                value={texts[activeText.type]}
                onChange={(e) => {
                  const { value } = e.target;
                  setTexts((prev) => ({ ...prev, [activeText.type]: value }));
                }}
                aria-label={activeText.label}
                placeholder={`${activeText.label}を入力`}
                rows={4}
                disabled={inputDisabled}
                className="mt-2 block w-full px-3 py-2.5 border border-gray-200 rounded-xl text-sm resize-none focus:outline-none focus:border-blue-400 focus:ring-1 focus:ring-blue-200 transition-colors disabled:bg-gray-50 disabled:text-gray-400"
              />
            )}
          </FieldRow>
        </div>

        <div className="mt-5 flex flex-col items-stretch gap-3 sm:flex-row sm:items-center sm:justify-between">
          <p className="text-xs text-gray-600">
            おすすめ度と口コミの両方が必須です。口コミは4つの項目のうち1つ以上入力してください。
          </p>
          <button
            type="submit"
            disabled={!canSubmit}
            className="flex shrink-0 items-center justify-center gap-2 px-6 py-3 md:px-6 md:py-3 bg-[#2B4DCA] text-white rounded-xl text-sm md:text-base hover:bg-blue-700 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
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
