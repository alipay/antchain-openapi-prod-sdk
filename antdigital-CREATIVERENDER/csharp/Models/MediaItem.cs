// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    // 逐素材解析结果
    public class MediaItem : TeaModel {
        [NameInMap("media_id")]
        [Validation(Required=false)]
        public string MediaId { get; set; }

        [NameInMap("entity_id")]
        [Validation(Required=false)]
        public string EntityId { get; set; }

        [NameInMap("type")]
        [Validation(Required=false)]
        public string Type { get; set; }

        [NameInMap("media_url")]
        [Validation(Required=false)]
        public string MediaUrl { get; set; }

        [NameInMap("media_caption")]
        [Validation(Required=false)]
        public string MediaCaption { get; set; }

        [NameInMap("usable")]
        [Validation(Required=false)]
        public bool? Usable { get; set; }

        [NameInMap("optimize")]
        [Validation(Required=false)]
        public string Optimize { get; set; }

        [NameInMap("eval_result")]
        [Validation(Required=false)]
        public string EvalResult { get; set; }

        [NameInMap("weight")]
        [Validation(Required=false)]
        public long? Weight { get; set; }

        [NameInMap("clips")]
        [Validation(Required=false)]
        public List<Clip> Clips { get; set; }

    }

}
