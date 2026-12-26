// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class BindIotxDevicesRequest : TeaModel {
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

        // 幂等操作号，≤128 字符
        [NameInMap("operation_id")]
        [Validation(Required=true)]
        public string OperationId { get; set; }

        // 信任设备 ID，≤128 字符；与 trustProductKey+deviceName 二选一
        [NameInMap("trust_device_id")]
        [Validation(Required=false)]
        public string TrustDeviceId { get; set; }

        // 信任产品 Key，≤128 字符；需与 deviceName 同时传
        [NameInMap("trust_product_key")]
        [Validation(Required=true)]
        public string TrustProductKey { get; set; }

        // 设备名称，≤255 字符；需与 trustProductKey 同时传
        [NameInMap("device_name")]
        [Validation(Required=true)]
        public string DeviceName { get; set; }

    }

}
