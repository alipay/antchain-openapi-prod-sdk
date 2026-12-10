// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class ResetAideviceBatchResponse : TeaModel {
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

        // 设备重置结果
        [NameInMap("device_batch_reset_result")]
        [Validation(Required=false)]
        public List<AiDeviceResetResult> DeviceBatchResetResult { get; set; }

        // 成功的设备id
        [NameInMap("success_device_list")]
        [Validation(Required=false)]
        public List<string> SuccessDeviceList { get; set; }

        // 失败的设备集合
        [NameInMap("fail_device_list")]
        [Validation(Required=false)]
        public List<string> FailDeviceList { get; set; }

    }

}
