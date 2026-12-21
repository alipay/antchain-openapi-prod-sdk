// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CLIPRODUCT.Models
{
    public class ApiaManualCreateRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 超时时间
        [NameInMap("timeout")]
        [Validation(Required=true)]
        public string Timeout { get; set; }

        // param
        [NameInMap("param")]
        [Validation(Required=false)]
        public OrderItem Param { get; set; }

    }

}
