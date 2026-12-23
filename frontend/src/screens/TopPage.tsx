import { useState, useEffect } from 'react';
import { BookOpen, BookMarked, Globe, GraduationCap, Languages, ChevronDown, ChevronUp, Search } from 'lucide-react';
import { Footer } from '../components/Footer';
import { ExternalLinkButton } from '../components/ExternalLinkButton';
import { Header } from '../components/Header';
import { GlossaryModal } from '../components/GlossaryModal';
import { PastYearsModal } from '../components/PastYearsModal';
import { PublicAdBanner } from '../components/PublicAdBanner';
import { getCategories, Category } from '../lib/api';
import { publicCategoryPath, publicTopPath, termLabels } from '../lib/public-routing';
import hamubasuLogo from '../assets/59962a0286c10949e8d3fa57e1256b8b69b96d84.png';
import bgPattern from '../assets/c00c039666ebe180d57a090c8744e0552d438ca4.png';
import titleImageFall from '../assets/image-1786800393446.png';
import titleImageSpring from '../assets/IMG_7139.png';

const quickLinkConfigs = [
  { slug: 'general-education', icon: <BookOpen className="w-5 h-5" /> },
  { slug: 'first-year-education', icon: <GraduationCap className="w-5 h-5" /> },
  { slug: 'foundation-list', icon: <BookMarked className="w-5 h-5" /> },
  { slug: 'information-literacy', icon: <Globe className="w-5 h-5" /> },
  { slug: 'english-japanese', icon: <Languages className="w-5 h-5" /> },
  { slug: 'english-native', icon: <Languages className="w-5 h-5" /> },
];

interface TopPageProps {
  academicYear: number;
  term: string;
}

export function TopPage({ academicYear, term }: TopPageProps) {
  const titleImage = term === 'spring' ? titleImageSpring : titleImageFall;
  const [specializedOpen, setSpecializedOpen] = useState(false);
  const [secondLanguageOpen, setSecondLanguageOpen] = useState(false);
  const [glossaryOpen, setGlossaryOpen] = useState(false);
  const [pastYearsOpen, setPastYearsOpen] = useState(false);
  const [categories, setCategories] = useState<Category[]>([]);
  const [error, setError] = useState<string | null>(null);

  // カテゴリデータをAPIから取得
  useEffect(() => {
    let cancelled = false;

    const fetchCategories = async () => {
      try {
        const response = await getCategories();
        if (!cancelled) {
          setCategories(response.items);
          setError(null);
        }
      } catch (err) {
        console.error('Failed to fetch categories:', err);
        if (!cancelled) {
          setCategories([]);
          setError('カテゴリを取得できませんでした。');
        }
      }
    };

    fetchCategories();
    return () => {
      cancelled = true;
    };
  }, []);

  const categoriesBySlug = new Map(categories.map((category) => [category.slug, category]));
  const quickLinks = quickLinkConfigs
    .map((config) => {
      const category = categoriesBySlug.get(config.slug);
      if (!category) {
        return null;
      }
      return {
        title: category.name,
        icon: config.icon,
        href: publicCategoryPath(academicYear, term, category.slug),
      };
    })
    .filter((link): link is { title: string; icon: JSX.Element; href: string } => Boolean(link));
  const specializedSlugs = [
    'modern-system',
    'science',
    'engineering',
    'agriculture',
    'veterinary',
    'medicine',
    'medical-rehab',
    'nursing',
    'human-life',
    'literature',
    'law',
    'economics',
    'commerce',
  ];
  const specializedCourses = specializedSlugs
    .map((slug) => {
      const category = categoriesBySlug.get(slug);
      return category ? { name: category.name, href: publicCategoryPath(academicYear, term, category.slug) } : null;
    })
    .filter((course): course is { name: string; href: string } => Boolean(course));

  const secondLanguageSlugs: { slug: string; name: string }[] = [
    { slug: 'chinese', name: '中国語' },
    { slug: 'korean', name: '朝鮮語' },
    { slug: 'russian', name: 'ロシア語' },
    { slug: 'german', name: 'ドイツ語' },
    { slug: 'french', name: 'フランス語' },
  ];
  const secondLanguageCourses = secondLanguageSlugs
    .map(({ slug, name }) => {
      const category = categoriesBySlug.get(slug);
      return category ? { name, href: publicCategoryPath(academicYear, term, category.slug) } : null;
    })
    .filter((course): course is { name: string; href: string } => Boolean(course));

  return (
    <div className="min-h-screen flex flex-col bg-gray-50">
      {/* ヘッダー */}
      <Header homeHref={publicTopPath(academicYear, term)} />
      
      <main className="flex-1">
        <div className="max-w-[1440px] mx-auto px-6 py-8">
          {/* 年度表示 */}
          <div className="text-center mb-6">
              <div className="flex justify-center mb-2">
              <img src={titleImage.src ?? titleImage} alt={`${academicYear}年度 ${termLabels[term] ?? term}`} className="h-12 md:h-16 w-auto" />
            </div>
            <p className="text-xs text-gray-500 mt-3">何かあれば @kurobasu_ocu まで連絡を。<br />落単・情報の誤りには一切責任を負いません。</p>
          </div>

          {/* 大学用語リンク */}
          <div className="text-center mb-8">
            <button
              onClick={() => setGlossaryOpen(true)}
              className="text-theme-primary hover:underline inline-flex items-center gap-1 font-bold"
            >
              大学用語はこちら
            </button>
            {/* 過去の年度リンク */}
            <div className="mt-2">
              <button
                onClick={() => setPastYearsOpen(true)}
                className="text-theme-primary hover:underline inline-flex items-center gap-1 font-bold"
              >
                過去の年度はこちら
              </button>
            </div>
          </div>

          {/* カテゴリボタン＆専門科目セクション - 統一背景 */}
          <div
            className="relative rounded-2xl overflow-hidden mb-6 px-4 py-6 md:p-6"
            style={{
              backgroundImage: `url(${bgPattern.src})`,
              backgroundSize: 'cover',
              backgroundPosition: 'center',
            }}
          >
            {error ? (
              <div className="bg-white rounded-xl p-4 text-sm text-red-700">{error}</div>
            ) : (
              <>
                {/* カテゴリボタン */}
                {quickLinks.length > 0 && (
                  <div className="grid grid-cols-2 md:grid-cols-3 gap-2.5 md:gap-4 mb-4">
                    {quickLinks.map((link) => (
                      <a
                        key={link.href}
                        href={link.href}
                        className="flex items-center gap-2 md:gap-3 p-2 md:p-2.5 bg-white rounded-xl hover:shadow-lg transition-all"
                      >
                        <div className="w-8 h-8 md:w-10 md:h-10 bg-theme-primary-light rounded-lg flex items-center justify-center shrink-0">
                          {link.icon}
                        </div>
                        <h3 className="font-bold leading-tight text-[11px] md:text-[14px] flex-1 min-w-0">{link.title}</h3>
                      </a>
                    ))}
                  </div>
                )}

                {/* 専門科目 + 第二外国語（カテゴリボタンと同じグリッドで幅・位置を揃える） */}
                <div className="grid grid-cols-2 md:grid-cols-3 gap-2.5 md:gap-4 items-start">
                  {/* 専門科目（PC:2/3・スマホ:1/2） */}
                  <div className="col-span-1 md:col-span-2">
                    {specializedCourses.length > 0 && (
                      <div className="rounded-xl overflow-hidden">
                        <button
                          onClick={() => setSpecializedOpen(!specializedOpen)}
                          className="w-full p-2 md:p-3 flex items-center justify-between hover:shadow-lg transition-all bg-white"
                        >
                          <div className="flex items-center gap-2 md:gap-3">
                            <div className="hidden md:flex w-10 h-10 bg-theme-primary-light rounded-lg items-center justify-center shrink-0">
                              <GraduationCap className="w-5 h-5" style={{ color: '#000000' }} />
                            </div>
                            <h3 className="font-bold text-[11px] md:text-[14px] whitespace-nowrap">専門科目</h3>
                          </div>
                          {specializedOpen ? (
                            <ChevronUp className="w-4 h-4 md:w-5 md:h-5 shrink-0" />
                          ) : (
                            <ChevronDown className="w-4 h-4 md:w-5 md:h-5 shrink-0" />
                          )}
                        </button>

                        {specializedOpen && (
                          <div className="px-3 pb-3 bg-white">
                            <div className="pt-3 grid grid-cols-1 gap-2">
                              {specializedCourses.map((course, index) => (
                                (course as any).disabled ? (
                                  <div
                                    key={index}
                                    className="px-3 py-2 bg-gray-200 rounded-lg text-center text-xs md:text-sm text-gray-500 cursor-not-allowed"
                                  >
                                    <div>{course.name}</div>
                                    <div className="text-xs text-red-600 mt-1">※修正中です</div>
                                  </div>
                                ) : (
                                  <a
                                    key={index}
                                    href={course.href}
                                    className="px-3 py-2 bg-gray-100 rounded-lg hover:bg-theme-primary-light transition-colors text-center text-xs md:text-sm"
                                  >
                                    {course.name}
                                  </a>
                                )
                              ))}
                            </div>
                          </div>
                        )}
                      </div>
                    )}
                  </div>

                  {/* 第二外国語（PC:1/3・スマホ:1/2） */}
                  <div className="col-span-1">
                    {secondLanguageCourses.length > 0 && (
                      <div className="rounded-xl overflow-hidden">
                        <button
                          onClick={() => setSecondLanguageOpen(!secondLanguageOpen)}
                          className="w-full p-2 md:p-3 flex items-center justify-between hover:shadow-lg transition-all bg-white"
                        >
                          <div className="flex items-center gap-2 md:gap-3">
                            <div className="hidden md:flex w-10 h-10 bg-theme-primary-light rounded-lg items-center justify-center shrink-0">
                              <Languages className="w-5 h-5" />
                            </div>
                            <h3 className="font-bold text-[11px] md:text-[14px] whitespace-nowrap">第二外国語</h3>
                          </div>
                          {secondLanguageOpen ? (
                            <ChevronUp className="w-4 h-4 md:w-5 md:h-5 shrink-0" />
                          ) : (
                            <ChevronDown className="w-4 h-4 md:w-5 md:h-5 shrink-0" />
                          )}
                        </button>

                        {secondLanguageOpen && (
                          <div className="px-3 pb-3 bg-white">
                            <div className="pt-2 flex flex-col gap-1.5">
                              {secondLanguageCourses.map((course) => (
                                <a
                                  key={course.href}
                                  href={course.href}
                                  className="px-3 py-2 bg-gray-100 rounded-lg hover:bg-theme-primary-light transition-colors text-left text-xs md:text-sm"
                                >
                                  {course.name}
                                </a>
                              ))}
                            </div>
                          </div>
                        )}
                      </div>
                    )}
                  </div>
                </div>
              </>
            )}
          </div>

          {/* 外部リンク */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
            <ExternalLinkButton
              href="https://hamubasu.com"
              logo={<img src={hamubasuLogo.src ?? hamubasuLogo} alt="ハムバス" className="h-full w-auto object-contain" />}
              label="ハムバス"
            />
            <ExternalLinkButton
              href="https://catalog.sp.omu.ac.jp/ja"
              logo={
                <div className="w-8 h-8 bg-theme-primary-light rounded-lg flex items-center justify-center">
                  <div className="relative">
                    <BookOpen className="w-4 h-4 text-theme-primary" />
                    <Search className="w-2.5 h-2.5 text-theme-primary absolute -bottom-0.5 -right-0.5" strokeWidth={2.5} />
                  </div>
                </div>
              }
              label="授業カタログ"
            />
          </div>

          <div className="flex justify-center mb-6">
            <div className="w-full md:w-[calc(50%-0.5rem)]">
              <PublicAdBanner academicYear={academicYear} term={term} />
            </div>
          </div>
        </div>
      </main>

      {/* 大学用語モーダル */}
      <GlossaryModal isOpen={glossaryOpen} onClose={() => setGlossaryOpen(false)} />

      {/* 過去の年度モーダル */}
      <PastYearsModal isOpen={pastYearsOpen} onClose={() => setPastYearsOpen(false)} />

      <Footer />
    </div>
  );
}
