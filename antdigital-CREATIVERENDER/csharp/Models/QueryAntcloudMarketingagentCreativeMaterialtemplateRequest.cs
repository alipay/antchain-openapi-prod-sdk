// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class QueryAntcloudMarketingagentCreativeMaterialtemplateRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        // 模板上传接口 antcloud.marketingagent.creative.materialtemplate.push 受理视频 AI 解析后返回的任务 ID。仅原发起用户在同一租户下可查询。任务不存在、无权访问或来源不符时统一返回 NOT_FOUND。
        [NameInMap("task_id")]
        [Validation(Required=true)]
        public string TaskId { get; set; }

    }

}
