// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class PushAntcloudMarketingagentCreativeMaterialtemplateRequest : TeaModel {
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

        // Creative 产品编码。可选 RETAIL（零售）或 FUND（基金）。
        [NameInMap("product_code")]
        [Validation(Required=true)]
        public string ProductCode { get; set; }

        // 固定传 VIDEO。支持 MP4、MOV、WEBM，文件扩展名须与类型一致，单文件最大 100 MiB。
        [NameInMap("material_type")]
        [Validation(Required=true)]
        public string MaterialType { get; set; }

        // 目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需要对应空间的素材管理权限。
        [NameInMap("space_type")]
        [Validation(Required=true)]
        public string SpaceType { get; set; }

        // 视频实际时长，必填。以秒为单位传十进制字符串，取值大于 0 且不超过 30，支持小数。
        [NameInMap("duration_seconds")]
        [Validation(Required=true)]
        public string DurationSeconds { get; set; }

        // 每次上传视频均必填，由调用方生成，最多 64 个字符。同一用户在同一租户重试同一次上传时沿用原值，以复用原任务。新文件或新请求使用新值。
        [NameInMap("request_id")]
        [Validation(Required=true)]
        public string RequestId { get; set; }

        // 模板展示名称。省略时使用上传文件的原文件名。
        [NameInMap("name")]
        [Validation(Required=false)]
        public string Name { get; set; }

        // 选填一个视频场景。GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
        [NameInMap("scene")]
        [Validation(Required=false)]
        public string Scene { get; set; }

    }

}
