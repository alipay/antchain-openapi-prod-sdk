// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    public class QueryAuthResponse : TeaModel {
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

        // 机构账号ID
        [NameInMap("organization_id")]
        [Validation(Required=false)]
        public string OrganizationId { get; set; }

        // 企业名称
        [NameInMap("name")]
        [Validation(Required=false)]
        public string Name { get; set; }

        // 统一社会信用代码
        [NameInMap("id_number")]
        [Validation(Required=false)]
        public string IdNumber { get; set; }

        // 授权状态：1 进行中、2 成功、3 失败、4 取消
        [NameInMap("status")]
        [Validation(Required=false)]
        public long? Status { get; set; }

        // 失败原因，status 为 3 时返回
        [NameInMap("fail_reason")]
        [Validation(Required=false)]
        public string FailReason { get; set; }

        // 授权生效时间，格式 yyyyMMdd
        [NameInMap("valid_start_time")]
        [Validation(Required=false)]
        public string ValidStartTime { get; set; }

        // 授权失效时间，格式 yyyyMMdd
        [NameInMap("valid_end_time")]
        [Validation(Required=false)]
        public string ValidEndTime { get; set; }

        // 授权书下载链接，仅成功时返回
        [NameInMap("auth_download_url")]
        [Validation(Required=false)]
        public string AuthDownloadUrl { get; set; }

    }

}
