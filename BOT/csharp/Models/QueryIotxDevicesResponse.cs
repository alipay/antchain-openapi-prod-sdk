// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class QueryIotxDevicesResponse : TeaModel {
        // 请求唯一ID，用于链路跟踪和问题排查
        [NameInMap("req_msg_id")]
        [Validation(Required=false)]
        public string ReqMsgId { get; set; }

        // 结果码，一般OK表示调用成功
        [NameInMap("result_code")]
        [Validation(Required=false)]
        public string ResultCode { get; set; }

        // 异常信息的文本描述
        [NameInMap("result_msg")]
        [Validation(Required=false)]
        public string ResultMsg { get; set; }

        // 操作号
        [NameInMap("operation_id")]
        [Validation(Required=false)]
        public string OperationId { get; set; }

        // 信任设备 ID
        [NameInMap("trust_device_id")]
        [Validation(Required=false)]
        public string TrustDeviceId { get; set; }

        // BOUND / UNBOUND
        [NameInMap("state")]
        [Validation(Required=false)]
        public string State { get; set; }

        // 操作后的绑定版本
        [NameInMap("binding_version")]
        [Validation(Required=false)]
        public string BindingVersion { get; set; }

        // array	设备列表，元素为 { trustDeviceId, trustProductKey, deviceName, bindingVersion }
        [NameInMap("devices")]
        [Validation(Required=false)]
        public List<BindQueryDevices> Devices { get; set; }

        // 下一页游标；没有更多时为 null
        [NameInMap("next_cursor")]
        [Validation(Required=false)]
        public string NextCursor { get; set; }

    }

}
