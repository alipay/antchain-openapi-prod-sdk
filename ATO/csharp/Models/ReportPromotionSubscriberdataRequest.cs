// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class ReportPromotionSubscriberdataRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 订阅方上报唯一ID，同一订阅方下全局唯一，用于幂等
        [NameInMap("report_id")]
        [Validation(Required=true, MaxLength=64)]
        public string ReportId { get; set; }

        // 商户类型（行业），本期仅 EDUCATION：教育培训
        [NameInMap("merchant_type")]
        [Validation(Required=true, MaxLength=32)]
        public string MerchantType { get; set; }

        // 业务类型，本期仅 AI_COMIC：AI漫剧
        [NameInMap("business_type")]
        [Validation(Required=true, MaxLength=32)]
        public string BusinessType { get; set; }

        // 用户手机号无盐MD5，32位小写十六进制
        [NameInMap("phone_md5")]
        [Validation(Required=true, MaxLength=128)]
        public string PhoneMd5 { get; set; }

        // 业务扩展参数，JSON对象字符串（扁平单层），按business_type约定key集合。AI_COMIC需含 call_time/is_connected/user_intention
        [NameInMap("business_param")]
        [Validation(Required=true, MaxLength=2048)]
        public string BusinessParam { get; set; }

    }

}
