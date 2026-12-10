// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class ResetAideviceBatchRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 需要重置的设备Id集合
        [NameInMap("device_ids")]
        [Validation(Required=true)]
        public List<string> DeviceIds { get; set; }

        // 重置类型：CLOUD_ONLY / CLOUD_AND_HARDWARE
        [NameInMap("reset_type")]
        [Validation(Required=true)]
        public string ResetType { get; set; }

    }

}
