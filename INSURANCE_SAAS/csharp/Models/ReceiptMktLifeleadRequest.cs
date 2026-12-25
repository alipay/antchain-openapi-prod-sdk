// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.INSURANCE_SAAS.Models
{
    public class ReceiptMktLifeleadRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        // 回执请求ID
        [NameInMap("request_id")]
        [Validation(Required=true)]
        public string RequestId { get; set; }

        // 保险营销项目ID
        [NameInMap("project_id")]
        [Validation(Required=true)]
        public string ProjectId { get; set; }

        // 线索接收请求时的请求id，用于命中线索批次
        [NameInMap("register_request_id")]
        [Validation(Required=true)]
        public string RegisterRequestId { get; set; }

        // 统一线索ID，须与该批次通知时一致
        [NameInMap("lead_id")]
        [Validation(Required=true)]
        public string LeadId { get; set; }

        // 外呼任务ID，蚂蚁据此映射加V链路
        [NameInMap("task_id")]
        [Validation(Required=true)]
        public string TaskId { get; set; }

        // 服务商外呼流水号
        [NameInMap("out_serial_no")]
        [Validation(Required=false)]
        public string OutSerialNo { get; set; }

        // 外呼回执明细的 JSON 字符串
        [NameInMap("message_detail")]
        [Validation(Required=true)]
        public string MessageDetail { get; set; }

        // 扩展字段（JSON 字符串）
        [NameInMap("ext_info")]
        [Validation(Required=false)]
        public string ExtInfo { get; set; }

        // 加密用户标识
        [NameInMap("encrypted_user_id")]
        [Validation(Required=false)]
        public string EncryptedUserId { get; set; }

        // 加密类型
        [NameInMap("encrypted_type")]
        [Validation(Required=false)]
        public string EncryptedType { get; set; }

    }

}
