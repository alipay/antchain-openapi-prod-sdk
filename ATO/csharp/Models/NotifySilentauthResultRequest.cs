// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class NotifySilentauthResultRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 授权流程ID
        [NameInMap("auth_id")]
        [Validation(Required=true)]
        public string AuthId { get; set; }

        // 授权状态：1 进行中、2 授权成功、3 授权失败、4 取消授权
        [NameInMap("status")]
        [Validation(Required=true)]
        public string Status { get; set; }

        // 授权失败原因，status 为 3 时返回
        [NameInMap("fail_reason")]
        [Validation(Required=false)]
        public string FailReason { get; set; }

        // 授权生效时间，格式 yyyyMMdd
        [NameInMap("valid_start_time")]
        [Validation(Required=false)]
        public string ValidStartTime { get; set; }

        // 授权失效时间，格式 yyyyMMdd
        [NameInMap("valid_end_time")]
        [Validation(Required=false)]
        public string ValidEndTime { get; set; }

    }

}
