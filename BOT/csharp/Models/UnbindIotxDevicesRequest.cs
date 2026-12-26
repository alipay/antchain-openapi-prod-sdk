// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class UnbindIotxDevicesRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 个人会话凭据，≤128 字符
        [NameInMap("consumer_token")]
        [Validation(Required=true)]
        public string ConsumerToken { get; set; }

        // 信任设备 ID，≤128 字符
        [NameInMap("trust_device_id")]
        [Validation(Required=true)]
        public string TrustDeviceId { get; set; }

        // 幂等操作号，≤128 字符
        [NameInMap("operation_id")]
        [Validation(Required=true)]
        public string OperationId { get; set; }

        // 当前绑定版本，必须与 bindingVersion 一致
        [NameInMap("expected_version")]
        [Validation(Required=true)]
        public string ExpectedVersion { get; set; }

    }

}
