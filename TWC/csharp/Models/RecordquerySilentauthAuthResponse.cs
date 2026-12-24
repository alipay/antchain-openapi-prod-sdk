// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    public class RecordquerySilentauthAuthResponse : TeaModel {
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

        // 组织机构名称
        [NameInMap("name")]
        [Validation(Required=false)]
        public string Name { get; set; }

        // 组织机构证件号
        [NameInMap("id_number")]
        [Validation(Required=false)]
        public string IdNumber { get; set; }

        // 授权生效时间
        // 格式：yyyy-mm-dd
        [NameInMap("start_time")]
        [Validation(Required=false)]
        public string StartTime { get; set; }

        // 授权失效时间
        // 格式：yyyy-mm-dd
        [NameInMap("end_time")]
        [Validation(Required=false)]
        public string EndTime { get; set; }

        // 授权状态：1 进行中、2 成功、3 失败、4 取消
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // 失败原因，status 为 3 时返回
        [NameInMap("fail_reason")]
        [Validation(Required=false)]
        public string FailReason { get; set; }

        // 授权资料下载地址
        // 授权类型为OFFLINE授权状态=1时返回
        [NameInMap("file_url")]
        [Validation(Required=false)]
        public string FileUrl { get; set; }

        // 授权流程签署链接，链接90天内有效
        // 授权类型为ONLINE授权状态=1时返回
        [NameInMap("sign_url")]
        [Validation(Required=false)]
        public string SignUrl { get; set; }

    }

}
