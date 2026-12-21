// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    // 混剪脚本
    public class MixScript : TeaModel {
        [NameInMap("script_index")]
        [Validation(Required=false)]
        public long? ScriptIndex { get; set; }

        [NameInMap("summary")]
        [Validation(Required=false)]
        public string Summary { get; set; }

        [NameInMap("need_original")]
        [Validation(Required=false)]
        public bool? NeedOriginal { get; set; }

        [NameInMap("direction")]
        [Validation(Required=false)]
        public string Direction { get; set; }

        [NameInMap("shots")]
        [Validation(Required=false)]
        public List<Shot> Shots { get; set; }

    }

}
