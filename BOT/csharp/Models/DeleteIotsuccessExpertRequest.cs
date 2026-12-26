// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class DeleteIotsuccessExpertRequest : TeaModel {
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

        // 待删除的客户专家ID
        [NameInMap("expert_id")]
        [Validation(Required=true)]
        public string ExpertId { get; set; }

        // 乐观修订号，必须与专家当前修订一致
        [NameInMap("expected_revision")]
        [Validation(Required=true)]
        public string ExpectedRevision { get; set; }

    }

}
