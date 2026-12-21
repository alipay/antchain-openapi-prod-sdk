// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    // 素材切片信息
    public class Clip : TeaModel {
        [NameInMap("clip_id")]
        [Validation(Required=false)]
        public string ClipId { get; set; }

        [NameInMap("frame_url")]
        [Validation(Required=false)]
        public string FrameUrl { get; set; }

        [NameInMap("in_sec")]
        [Validation(Required=false)]
        public long? InSec { get; set; }

        [NameInMap("out_sec")]
        [Validation(Required=false)]
        public long? OutSec { get; set; }

        [NameInMap("caption")]
        [Validation(Required=false)]
        public string Caption { get; set; }

        [NameInMap("aes_score")]
        [Validation(Required=false)]
        public long? AesScore { get; set; }

        [NameInMap("subject_tag")]
        [Validation(Required=false)]
        public string SubjectTag { get; set; }

        [NameInMap("cut_by")]
        [Validation(Required=false)]
        public string CutBy { get; set; }

    }

}
