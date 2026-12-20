import { Badge } from '@/components/ui/badge';
import { Card } from '@/components/ui/card';
import type { OfferingTagCount } from '@/lib/api';

interface OfferingTagResultsProps {
  tags: OfferingTagCount[];
  loading?: boolean;
  error?: string | null;
}

// 「みんなが付けたタグ」: 件数の多い順に並べ、0件のタグは出さない
export function OfferingTagResults({ tags, loading = false, error = null }: OfferingTagResultsProps) {
  const visibleTags = tags
    .filter((tag) => tag.count > 0)
    .sort((a, b) => b.count - a.count);

  let body;
  if (loading) {
    body = <p className="text-xs md:text-sm text-gray-600">タグを読み込んでいます。</p>;
  } else if (error) {
    body = <p className="text-xs md:text-sm text-gray-600">{error}</p>;
  } else if (visibleTags.length === 0) {
    body = <p className="text-xs md:text-sm text-gray-600">まだタグがつけられていないようです</p>;
  } else {
    body = (
      <div className="flex flex-wrap gap-2">
        {visibleTags.map((tag) => (
          <Badge
            key={tag.key}
            className="gap-1.5 rounded-full border-blue-200 bg-blue-50 px-3 py-1.5 text-xs md:text-sm font-normal text-[#2B4DCA]"
          >
            {tag.label}
            <span className="font-semibold">{tag.count}</span>
          </Badge>
        ))}
      </div>
    );
  }

  return (
    // ui/card の Card を使い、既定の flex/gap/色は上書きして他のカードと同じ見た目にする
    <Card className="mb-6 block gap-0 rounded-xl border border-gray-200 bg-white p-4 text-inherit md:p-6">
      <h2 className="mb-3 text-base md:text-lg">みんなが付けたタグ</h2>
      {body}
    </Card>
  );
}
