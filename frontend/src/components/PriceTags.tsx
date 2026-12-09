import { Flex } from "@radix-ui/themes";
import { useTranslation } from "react-i18next";
import { currencyForDisplay } from "@/lib/currency";

const cycleKeys: Array<[number, number, string]> = [
  [27, 32, "common.monthly"],
  [87, 95, "common.quarterly"],
  [175, 185, "common.semi_annual"],
  [360, 370, "common.annual"],
  [720, 750, "common.biennial"],
  [1080, 1150, "common.triennial"],
  [1800, 1850, "common.quinquennial"],
];

const PriceTags = ({
  price = 0,
  billing_cycle = 30,
  currency = "¥",
  expired_at,
  tags = "",
  ...props
}: {
  expired_at?: string | number | null;
  price?: number;
  billing_cycle?: number;
  currency?: string;
  tags?: string;
} & React.ComponentProps<typeof Flex>) => {
  const [t] = useTranslation();

  const expirationDays = (() => {
    if (expired_at === null || expired_at === undefined || expired_at === "") {
      return null;
    }
    const timestamp = new Date(expired_at).getTime();
    if (!Number.isFinite(timestamp)) return null;
    return Math.ceil((timestamp - Date.now()) / (1000 * 60 * 60 * 24));
  })();
  const displayPrice = Number.isInteger(price)
    ? String(price)
    : price.toFixed(2).replace(/0+$/, "").replace(/\.$/, "");
  const cycle = billing_cycle == -1
    ? t("common.once")
    : (() => {
        const match = cycleKeys.find(([low, high]) => billing_cycle >= low && billing_cycle <= high);
        return match ? t(match[2]) : `${billing_cycle} ${t("nodeCard.time_day")}`;
      })();
  const expiry = expirationDays === null || expirationDays > 36500
    ? { text: t("common.long_term"), tone: "normal" }
    : expirationDays <= 0
      ? { text: t("common.expired"), tone: "danger" }
      : {
          text: t("common.days_left", { count: expirationDays }),
          tone: expirationDays <= 7 ? "danger" : expirationDays <= 15 ? "warning" : "normal",
        };

  return (
    <Flex direction="column" gap="1" className="admin-billing" {...props}>
      {price != 0 && (
        <span className="admin-billing-line">
          <span className="admin-billing-price">
            {price == -1 ? t("common.free") : `${currencyForDisplay(currency)}${displayPrice}`}
          </span>
          <span className="admin-billing-cycle">/ {cycle}</span>
          <span className="admin-billing-expiry" data-tone={expiry.tone}>{expiry.text}</span>
        </span>
      )}
      <CustomTags tags={tags} />
    </Flex>
  );
};

const CustomTags = ({ tags }: { tags?: string }) => {
  const tagList = (tags ?? "")
    .split(";")
    .map((tag) => tag.replace(/<\w+>$/, "").trim())
    .filter(Boolean);
  if (tagList.length === 0) return null;
  return (
    <span className="admin-billing-tags">
      {tagList.map((tag, index) => (
        <span key={index} className="admin-billing-tag" title={tag}>{tag}</span>
      ))}
    </span>
  );
};

export default PriceTags;
