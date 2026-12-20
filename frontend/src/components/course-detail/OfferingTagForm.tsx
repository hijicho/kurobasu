import { useEffect, useState } from 'react';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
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
import type { OfferingTagCount } from '@/lib/api';

interface OfferingTagFormProps {
  // 選べるタグの一覧（API が返す定義済みタグ）
  tags: OfferingTagCount[];
  // 自分がいま付けているタグの key
  yourTags: string[];
  saving?: boolean;
  message?: string | null;
  onSave: (tagKeys: string[]) => void;
}

function sameKeys(a: string[], b: string[]) {
  return a.length === b.length && a.every((key) => b.includes(key));
}

// 「この授業にタグ付けする」: 複数選択して「反映する」で自分のタグを置き換える
export function OfferingTagForm({ tags, yourTags, saving = false, message = null, onSave }: OfferingTagFormProps) {
  const [selected, setSelected] = useState<string[]>(yourTags);
  const [confirmOpen, setConfirmOpen] = useState(false);

  useEffect(() => {
    setSelected(yourTags);
  }, [yourTags]);

  const unchanged = sameKeys(selected, yourTags);

  return (
    // ui/card の Card を使い、既定の flex/gap/色は上書きして他のカードと同じ見た目にする
    <Card className="block gap-0 rounded-2xl border border-gray-200 bg-white p-4 text-inherit md:p-6">
      <p className="text-sm font-medium text-gray-700">この授業にタグ付けする</p>
      <p className="mb-3 text-xs md:text-sm text-gray-600">当てはまるタグを選んでください。複数選べます。</p>

      <ToggleGroup
        type="multiple"
        value={selected}
        onValueChange={setSelected}
        disabled={saving}
        className="flex w-full flex-wrap gap-2"
      >
        {tags.map((tag) => (
          <ToggleGroupItem
            key={tag.key}
            value={tag.key}
            className="h-auto min-w-0 flex-none rounded-full first:rounded-full last:rounded-full border border-gray-200 bg-white px-3 py-1.5 text-sm font-normal text-gray-600 transition-colors hover:border-blue-200 hover:bg-blue-50 hover:text-gray-600 data-[state=on]:border-[#2B4DCA] data-[state=on]:bg-[#2B4DCA] data-[state=on]:text-white disabled:cursor-not-allowed disabled:opacity-50"
          >
            {tag.label}
          </ToggleGroupItem>
        ))}
      </ToggleGroup>

      <div className="mt-2 flex flex-wrap items-center gap-3 md:mt-3">
        {/* おすすめ度の「反映する」と同じく、確認してから送信する。
            ui/button の Button は ref を受け取れない（React 18）ため、
            AlertDialogTrigger は使わず、開閉を状態で管理する */}
        <Button
          type="button"
          onClick={() => setConfirmOpen(true)}
          disabled={saving || unchanged}
          className="h-auto rounded-lg bg-[#2B4DCA] px-4 py-2 text-sm font-medium text-white transition hover:bg-[#243fa8] disabled:pointer-events-auto disabled:cursor-not-allowed disabled:opacity-50"
        >
          {saving ? '送信中…' : '反映する'}
        </Button>
        <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
          <AlertDialogContent className="bg-white">
            <AlertDialogHeader>
              <AlertDialogTitle className="text-black">タグを投稿しますか？</AlertDialogTitle>
              <AlertDialogDescription className="text-gray-600">
                皆様の評価の上で成り立っています。くれぐれも正当な評価をお願いいたします。
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel className="border-gray-200 bg-white text-black hover:bg-gray-50">
                キャンセル
              </AlertDialogCancel>
              <AlertDialogAction
                onClick={() => onSave(selected)}
                disabled={saving}
                className="bg-[#2B4DCA] text-white hover:bg-[#243fa8] disabled:cursor-not-allowed disabled:opacity-50"
              >
                投稿する
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
        {message ? <p className="text-sm text-gray-600">{message}</p> : null}
      </div>
    </Card>
  );
}
