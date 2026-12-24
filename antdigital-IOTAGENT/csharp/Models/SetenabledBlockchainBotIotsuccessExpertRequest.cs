// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class SetenabledBlockchainBotIotsuccessExpertRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 云实例ID，认证租户内归属校验
        [NameInMap("instance_id")]
        [Validation(Required=true)]
        public string InstanceId { get; set; }

        // 专家插件ID
        [NameInMap("expert_id")]
        [Validation(Required=true)]
        public string ExpertId { get; set; }

        // 更新时携带的乐观修订号
        [NameInMap("expected_revision")]
        [Validation(Required=true)]
        public string ExpectedRevision { get; set; }

        // 是否启用
        [NameInMap("enabled")]
        [Validation(Required=true)]
        public bool? Enabled { get; set; }

    }

}
