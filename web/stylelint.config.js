// Stylelint: CSS kuralları (npm run lint)
export default {
  extends: ['stylelint-config-standard'],
  rules: {
    // sınıf adları kısa (ör. .sh, .eyb, .rvi): küçük harf ve tire
    'selector-class-pattern': '^[a-z][a-z0-9]*(-[a-z0-9]+)*$',
    'keyframes-name-pattern': '^[a-z][a-zA-Z0-9]*$',
    // ilgili kurallar boş satırsız gruplanır (ör. bir bileşenin durumları, art arda @keyframes)
    'rule-empty-line-before': null,
    'at-rule-empty-line-before': null,
    'custom-property-empty-line-before': null,
    // tek dosyalık tasarım sisteminde sıra bilinçli (temel → bileşen → hareket → duyarlı)
    'no-descending-specificity': null,
    // yazı tipi adları (Inter, BlinkMacSystemFont, Consolas) özgün yazımıyla kalır
    'value-keyword-case': ['lower', { ignoreKeywords: ['Inter', 'BlinkMacSystemFont', 'Consolas'] }],
    // Safari'nin eski sürümleri bunları yalnızca -webkit- önekiyle tanır: önekli hâl korunur
    'property-no-vendor-prefix': [true, { ignoreProperties: [/^-webkit-(backdrop-filter|background-clip|mask|mask-composite|text-size-adjust)$/] }],
  },
};
