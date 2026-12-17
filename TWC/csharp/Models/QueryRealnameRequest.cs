// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    public class QueryRealnameRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 实名认证流程ID
        [NameInMap("flow_id")]
        [Validation(Required=true)]
        public string FlowId { get; set; }

        // 来源租户ID，归属校验
        [NameInMap("src_tenant_id")]
        [Validation(Required=false)]
        public string SrcTenantId { get; set; }

        // 来源商户统一社会信用代码，归属校验
        [NameInMap("src_merchant_id")]
        [Validation(Required=false)]
        public string SrcMerchantId { get; set; }

    }

}
