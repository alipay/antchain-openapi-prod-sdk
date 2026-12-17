// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class QueryInnerLeadprefilterRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 租户id
        [NameInMap("tenant_id")]
        [Validation(Required=true)]
        public string TenantId { get; set; }

        // 咨询用户标识id
        [NameInMap("lead_id")]
        [Validation(Required=true)]
        public string LeadId { get; set; }

        // 咨询用户标识id的类型例如：MOBILE_MD5/MOBILE_SHA256
        [NameInMap("lead_type")]
        [Validation(Required=true)]
        public string LeadType { get; set; }

        // 策略id，对应平台上的策略id
        [NameInMap("strategy_id")]
        [Validation(Required=true)]
        public string StrategyId { get; set; }

        // 用于追踪排查问题
        [NameInMap("trace_id")]
        [Validation(Required=false)]
        public string TraceId { get; set; }

    }

}
