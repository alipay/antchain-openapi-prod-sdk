// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class PushAntcloudMarketingagentCreativeMaterialRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        // string
        /// <summary>
        /// <para>待上传文件</para>
        /// </summary>
        [NameInMap("fileObject")]
        [Validation(Required=false)]
        public Stream FileObject { get; set; }

        /// <summary>
        /// <para>待上传文件名</para>
        /// </summary>
        [NameInMap("fileObjectName")]
        [Validation(Required=false)]
        public string FileObjectName { get; set; }

        [NameInMap("file_id")]
        [Validation(Required=true)]
        public string FileId { get; set; }

        // 产品类型
        [NameInMap("product_code")]
        [Validation(Required=true)]
        public string ProductCode { get; set; }

        // 素材用途，必填，二选一。INPUT_ELEMENT（输入元素）用于登记创作时直接使用的素材，例如商品原图。REFERENCE_STYLE（参考样式）用于登记供创作时参考风格或构图的素材，例如参考海报。
        [NameInMap("material_usage")]
        [Validation(Required=true)]
        public string MaterialUsage { get; set; }

        // 固定传 SINGLE，每次登记一个文件。
        [NameInMap("material_form")]
        [Validation(Required=true)]
        public string MaterialForm { get; set; }

        // 素材文件类型，须与上传文件的扩展名匹配。可选 IMAGE（图片）、VIDEO（视频）、FONT（字体）、ANIMATION（动画）、AUDIO（音频）。
        [NameInMap("material_type")]
        [Validation(Required=true)]
        public string MaterialType { get; set; }

        // 素材登记的目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需具备对应空间的素材管理权限。
        [NameInMap("space_type")]
        [Validation(Required=true)]
        public string SpaceType { get; set; }

        // 后续要做 AI 解析就要传,单文件音视频时长
        [NameInMap("duration_seconds")]
        [Validation(Required=false)]
        public string DurationSeconds { get; set; }

        // 素材名， 不传用文件名
        [NameInMap("name")]
        [Validation(Required=false)]
        public string Name { get; set; }

        // 素材使用场景，可省略。填写时选一个编码。
        // 图片与营销场景可选 PRODUCT_IMAGE（商品主图）、PRODUCT_DETAIL_IMAGE（商品详情图）、PRODUCT_ORIGINAL_IMAGE（商品原图）、BANNER（横幅／店招）、SHORT_VIDEO_COVER（自媒体封面）、POSTER（海报／营销活动图）、DIGITAL_HUMAN_IMAGE（数字人形象）、STORE_LOGO（店招／标志）、VIDEO_STICKER（直播贴片）、IMG_OPT（图片优化）。
        // 基金长图与卡片可选 FUND_LONG_IMAGE（基金长图）、SHELF_CARD（货架卡）、FULL_SCREEN_CARD（霸屏卡）、DIRECT_CARD（直达卡）。
        // 视频业务场景可选 GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
        // 其他取值有 FONT（字体）、AUDIO（音频）、VIDEO（视频）、IP_IMAGE（IP 形象）、BRAND_VI（品牌视觉识别）、QR_CODE（二维码）、OTHER（其他）。
        [NameInMap("scene")]
        [Validation(Required=false)]
        public string Scene { get; set; }

    }

}
